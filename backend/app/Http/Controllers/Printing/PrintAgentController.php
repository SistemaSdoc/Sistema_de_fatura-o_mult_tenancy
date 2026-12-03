<?php

namespace App\Http\Controllers\Printing;

use App\Http\Controllers\Controller;
use App\Services\Printing\PrintPairingService;
use App\Services\Printing\PrintQueueService;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

class PrintAgentController extends Controller
{
    /**
     * Emparelha um agente local através de um código temporário.
     * A credencial é devolvida apenas nesta resposta.
     */
    public function pair(
        Request $request,
        PrintPairingService $pairingService
    ): JsonResponse {
        $data = $request->validate([
            'code' => ['required', 'string', 'size:8'],
            'name' => ['required', 'string', 'max:100'],
            'hostname' => ['nullable', 'string', 'max:255'],
            'platform' => ['required', 'string', 'in:linux,windows,darwin'],
            'architecture' => ['nullable', 'string', 'max:50'],
            'agent_version' => ['nullable', 'string', 'max:30'],
            'capabilities' => ['nullable', 'array'],
            'metadata' => ['nullable', 'array'],
        ]);

        $result = $pairingService->pair(
            $data['code'],
            $data
        );

        return response()->json([
            'message' => 'Agente emparelhado com sucesso.',
            'agent' => [
                'id' => $result['agent']->id,
                'name' => $result['agent']->name,
                'platform' => $result['agent']->platform,
                'paired_at' => $result['agent']->paired_at?->toIso8601String(),
            ],
            'credential' => $result['credential'],
        ], 201);
    }

    /**
     * Confirma que o agente continua activo.
     */
    public function heartbeat(Request $request): JsonResponse
    {
        $data = $request->validate([
            'agent_version' => ['sometimes', 'nullable', 'string', 'max:30'],
        ]);

        $agent = $request->attributes->get('print_agent');

        $agent->last_seen_at = now();

        if (array_key_exists('agent_version', $data)) {
            $agent->agent_version = $data['agent_version'];
        }

        $agent->save();

        return response()->json([
            'status' => 'active',
            'agent_id' => $agent->id,
            'server_time' => now()->toIso8601String(),
        ]);
    }

    /**
     * Sincroniza as impressoras descobertas pelo agente.
     * A descoberta fica associada ao agente no landlord.
     */
    public function syncPrinters(Request $request): JsonResponse
    {
        $data = $request->validate([
            'printers' => ['present', 'array', 'max:100'],
            'printers.*.name' => ['required', 'string', 'max:150'],
            'printers.*.queue' => ['required', 'string', 'max:255'],
            'printers.*.type' => ['nullable', 'string', 'max:40'],
            'printers.*.uri' => ['nullable', 'string', 'max:500'],
            'printers.*.status' => ['nullable', 'string', 'max:40'],
            'printers.*.is_default' => ['nullable', 'boolean'],
        ]);

        $agent = $request->attributes->get('print_agent');
        $empresa = $request->attributes->get('print_empresa');

        $metadata = $agent->metadata ?? [];
        $metadata['discovered_printers'] = $data['printers'];
        $metadata['printers_synced_at'] = now()->toIso8601String();

        $agent->metadata = $metadata;
        $agent->last_seen_at = now();
        $agent->save();

        if ($empresa->modo === 'singular') {
            $empresa->conectar();

            $configured = \App\Models\Tenant\Impressora::query()
                ->where('ativo', true)
                ->get(['id', 'nome', 'queue', 'tipo', 'is_default']);
        } else {
            $configured = \App\Models\Shared\Impressora::query()
                ->where('tenant_id', $empresa->id)
                ->where('ativo', true)
                ->get(['id', 'nome', 'queue', 'tipo', 'is_default']);
        }

        return response()->json([
            'success' => true,
            'agent_id' => $agent->id,
            'discovered_count' => count($data['printers']),
            'configured_printers' => $configured,
            'synced_at' => $metadata['printers_synced_at'],
        ]);
    }


    /**
     * Reclama o próximo trabalho disponível para este agente.
     */
    public function claimJob(
        Request $request,
        PrintQueueService $queue
    ): JsonResponse {
        $agent = $request->attributes->get('print_agent');

        $agent->last_seen_at = now();
        $agent->save();

        $job = $queue->claim($agent);

        return response()->json([
            'success' => true,
            'job' => $job,
        ]);
    }

    /**
     * Confirma o início da impressão.
     */
    public function startJob(
        Request $request,
        string $job,
        PrintQueueService $queue
    ): JsonResponse {
        $data = $request->validate([
            'lease_token' => ['required', 'string', 'size:64'],
        ]);

        $result = $queue->start(
            $request->attributes->get('print_agent'),
            $job,
            $data['lease_token']
        );

        return response()->json([
            'success' => true,
            'status' => $result->status,
            'job_id' => $result->id,
        ]);
    }

    /**
     * Confirma que a impressora concluiu o trabalho.
     */
    public function completeJob(
        Request $request,
        string $job,
        PrintQueueService $queue
    ): JsonResponse {
        $data = $request->validate([
            'lease_token' => ['required', 'string', 'size:64'],
            'metadata' => ['nullable', 'array'],
        ]);

        $result = $queue->complete(
            $request->attributes->get('print_agent'),
            $job,
            $data['lease_token'],
            $data['metadata'] ?? []
        );

        return response()->json([
            'success' => true,
            'status' => $result->status,
            'job_id' => $result->id,
        ]);
    }

    /**
     * Comunica falha ou resultado desconhecido.
     */
    public function failJob(
        Request $request,
        string $job,
        PrintQueueService $queue
    ): JsonResponse {
        $data = $request->validate([
            'lease_token' => ['required', 'string', 'size:64'],
            'certainty' => ['required', 'in:not_printed,unknown'],
            'error_code' => ['nullable', 'string', 'max:80'],
            'error_message' => ['nullable', 'string', 'max:2000'],
        ]);

        $result = $queue->fail(
            $request->attributes->get('print_agent'),
            $job,
            $data['lease_token'],
            $data['certainty'],
            $data['error_code'] ?? null,
            $data['error_message'] ?? null
        );

        return response()->json([
            'success' => true,
            'status' => $result->status,
            'job_id' => $result->id,
        ]);
    }

}
