<?php

namespace App\Services\Printing;

use App\Models\Printing\PrintAgent;
use App\Models\Printing\PrintJob;
use App\Models\Printing\PrintJobLog;
use Illuminate\Support\Facades\Crypt;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Str;
use Illuminate\Validation\ValidationException;

class PrintQueueService
{
    /**
     * Coloca um trabalho na fila.
     * $payload contém os bytes ESC/POS originais.
     */
    public function enqueue(
        string $empresaId,
        string $idempotencyKey,
        string $payload,
        array $options = []
    ): PrintJob {
        $key = hash('sha256', $idempotencyKey);

        $existing = PrintJob::where('empresa_id', $empresaId)
            ->where('idempotency_key', $key)
            ->first();

        if ($existing) {
            return $existing;
        }

        try {
            return DB::connection('landlord')->transaction(
                function () use ($empresaId, $key, $payload, $options) {
                    $job = PrintJob::create([
                        'empresa_id' => $empresaId,
                        'agent_id' => $options['agent_id'] ?? null,
                        'printer_id' => $options['printer_id'] ?? null,
                        'document_type' => $options['document_type'] ?? null,
                        'document_id' => $options['document_id'] ?? null,
                        'payload_encrypted' => Crypt::encryptString(
                            base64_encode($payload)
                        ),
                        'status' => PrintJob::QUEUED,
                        'priority' => $options['priority'] ?? 5,
                        'max_attempts' => $options['max_attempts'] ?? 3,
                        'idempotency_key' => $key,
                    ]);

                    $this->log(
                        $job,
                        null,
                        'queued',
                        'Trabalho colocado na fila.'
                    );

                    return $job;
                }
            );
        } catch (\Illuminate\Database\QueryException $exception) {
            // Protege contra duas requisições simultâneas com a mesma chave.
            $existing = PrintJob::where('empresa_id', $empresaId)
                ->where('idempotency_key', $key)
                ->first();

            if ($existing) {
                return $existing;
            }

            throw $exception;
        }
    }

    /**
     * Recupera leases expirados e reclama o próximo trabalho.
     */
    public function claim(PrintAgent $agent): ?array
    {
        return DB::connection('landlord')->transaction(
            function () use ($agent) {
                $now = now();

                // Um trabalho que ainda não começou pode voltar à fila.
                $expiredClaims = PrintJob::where('empresa_id', $agent->empresa_id)
                    ->where('status', PrintJob::CLAIMED)
                    ->whereNotNull('lease_expires_at')
                    ->where('lease_expires_at', '<=', $now)
                    ->lockForUpdate()
                    ->get();

                foreach ($expiredClaims as $expired) {
                    $expired->update([
                        'status' => PrintJob::QUEUED,
                        'agent_id' => null,
                        'lease_token' => null,
                        'lease_expires_at' => null,
                    ]);

                    $this->log(
                        $expired,
                        $agent->id,
                        'lease_expired',
                        'Lease expirou antes do início da impressão.'
                    );
                }

                // Se já começou, não repetir automaticamente:
                // não sabemos se a impressora recebeu o trabalho.
                $expiredPrinting = PrintJob::where('empresa_id', $agent->empresa_id)
                    ->where('status', PrintJob::PRINTING)
                    ->whereNotNull('lease_expires_at')
                    ->where('lease_expires_at', '<=', $now)
                    ->lockForUpdate()
                    ->get();

                foreach ($expiredPrinting as $expired) {
                    $expired->update([
                        'status' => PrintJob::UNKNOWN,
                        'lease_token' => null,
                        'lease_expires_at' => null,
                        'error_code' => 'LEASE_EXPIRED_PRINTING',
                        'error_message' => 'Lease expirou durante a impressão. Resultado não confirmado.',
                    ]);

                    $this->log(
                        $expired,
                        $agent->id,
                        'unknown',
                        'Resultado desconhecido após expiração do lease.'
                    );
                }

                $job = PrintJob::where('empresa_id', $agent->empresa_id)
                    ->where('status', PrintJob::QUEUED)
                    ->whereColumn('attempts', '<', 'max_attempts')
                    ->where(function ($query) use ($agent) {
                        $query->whereNull('agent_id')
                            ->orWhere('agent_id', $agent->id);
                    })
                    ->orderBy('priority')
                    ->orderBy('queued_at')
                    ->lockForUpdate()
                    ->first();

                if (!$job) {
                    return null;
                }

                $leaseToken = bin2hex(random_bytes(32));

                $job->update([
                    'agent_id' => $agent->id,
                    'status' => PrintJob::CLAIMED,
                    'attempts' => $job->attempts + 1,
                    'lease_token' => $leaseToken,
                    'lease_expires_at' => $now->copy()->addSeconds(90),
                    'claimed_at' => $now,
                ]);

                $this->log(
                    $job,
                    $agent->id,
                    'claimed',
                    'Trabalho reclamado pelo agente.'
                );

                return [
                    'id' => $job->id,
                    'printer_id' => $job->printer_id,
                    'document_type' => $job->document_type,
                    'document_id' => $job->document_id,
                    'attempt' => $job->attempts,
                    'lease_token' => $leaseToken,
                    'lease_expires_at' => $job->lease_expires_at->toIso8601String(),
                    'payload_base64' => Crypt::decryptString($job->payload_encrypted),
                ];
            },
            3
        );
    }

    public function start(
        PrintAgent $agent,
        string $jobId,
        string $leaseToken
    ): PrintJob {
        return DB::connection('landlord')->transaction(
            function () use ($agent, $jobId, $leaseToken) {
                $job = $this->findOwnedJob($agent, $jobId, $leaseToken);

                abort_unless(
                    $job->status === PrintJob::CLAIMED,
                    409,
                    'O trabalho não está no estado claimed.'
                );

                $job->update([
                    'status' => PrintJob::PRINTING,
                    'started_at' => now(),
                    'lease_expires_at' => now()->addSeconds(120),
                ]);

                $this->log(
                    $job,
                    $agent->id,
                    'printing',
                    'Agente confirmou o início da impressão.'
                );

                return $job;
            },
            3
        );
    }

    public function complete(
        PrintAgent $agent,
        string $jobId,
        string $leaseToken,
        array $metadata = []
    ): PrintJob {
        return DB::connection('landlord')->transaction(
            function () use ($agent, $jobId, $leaseToken, $metadata) {
                $job = $this->findOwnedJob($agent, $jobId, $leaseToken);

                abort_unless(
                    $job->status === PrintJob::PRINTING,
                    409,
                    'O trabalho não está no estado printing.'
                );

                $job->update([
                    'status' => PrintJob::PRINTED,
                    'completed_at' => now(),
                    'lease_token' => null,
                    'lease_expires_at' => null,
                    'result_metadata' => $metadata,
                    'error_code' => null,
                    'error_message' => null,
                ]);

                $this->log(
                    $job,
                    $agent->id,
                    'printed',
                    'Agente confirmou a conclusão da impressão.',
                    $metadata
                );

                return $job;
            },
            3
        );
    }

    /**
     * certainty:
     * - not_printed: agente garante que nada foi enviado à impressora.
     * - unknown: não é possível confirmar se houve impressão.
     */
    public function fail(
        PrintAgent $agent,
        string $jobId,
        string $leaseToken,
        string $certainty,
        ?string $errorCode = null,
        ?string $errorMessage = null
    ): PrintJob {
        return DB::connection('landlord')->transaction(
            function () use (
                $agent,
                $jobId,
                $leaseToken,
                $certainty,
                $errorCode,
                $errorMessage
            ) {
                $job = $this->findOwnedJob($agent, $jobId, $leaseToken);

                abort_unless(
                    in_array($job->status, [
                        PrintJob::CLAIMED,
                        PrintJob::PRINTING,
                    ], true),
                    409,
                    'O trabalho não pode ser marcado como falhado neste estado.'
                );

                $canRetry = $certainty === 'not_printed'
                    && $job->attempts < $job->max_attempts;

                $newStatus = $certainty === 'unknown'
                    ? PrintJob::UNKNOWN
                    : ($canRetry ? PrintJob::QUEUED : PrintJob::FAILED);

                $job->update([
                    'status' => $newStatus,
                    'agent_id' => $canRetry ? null : $agent->id,
                    'lease_token' => null,
                    'lease_expires_at' => null,
                    'error_code' => $errorCode,
                    'error_message' => $errorMessage,
                ]);

                $this->log(
                    $job,
                    $agent->id,
                    $newStatus,
                    $errorMessage ?? 'Agente comunicou uma falha.',
                    ['certainty' => $certainty]
                );

                return $job;
            },
            3
        );
    }

    private function findOwnedJob(
        PrintAgent $agent,
        string $jobId,
        string $leaseToken
    ): PrintJob {
        $job = PrintJob::where('id', $jobId)
            ->where('empresa_id', $agent->empresa_id)
            ->where('agent_id', $agent->id)
            ->lockForUpdate()
            ->firstOrFail();

        abort_unless(
            $job->lease_token
                && hash_equals($job->lease_token, $leaseToken),
            409,
            'Lease inválido ou já substituído.'
        );

        abort_unless(
            $job->lease_expires_at
                && $job->lease_expires_at->isFuture(),
            409,
            'Lease expirado. O agente deve reclamar novamente.'
        );

        return $job;
    }

    private function log(
        PrintJob $job,
        ?string $agentId,
        string $event,
        ?string $message = null,
        array $metadata = []
    ): void {
        PrintJobLog::create([
            'empresa_id' => $job->empresa_id,
            'job_id' => $job->id,
            'agent_id' => $agentId,
            'event' => $event,
            'message' => $message,
            'metadata' => $metadata ?: null,
        ]);
    }
}
