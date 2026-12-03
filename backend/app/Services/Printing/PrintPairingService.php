<?php
namespace App\Services\Printing;

use App\Models\Printing\PrintAgent;
use App\Models\Printing\PrintPairingCode;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\ValidationException;

class PrintPairingService
{
    /**
     * Cria um código de associação válido durante 5 minutos.
     * O código original só é devolvido neste momento.
     */
    public function createCode(
        string $empresaId,
        ?string $userId = null
    ): array {
        $alphabet = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789';

        do {
            $code = '';

            for ($i = 0; $i < 8; $i++) {
                $code .= $alphabet[random_int(0, strlen($alphabet) - 1)];
            }

            $hash = hash('sha256', $code);
        } while (
            PrintPairingCode::where('code_hash', $hash)->exists()
        );

        $pairing = PrintPairingCode::create([
            'empresa_id' => $empresaId,
            'created_by_user_id' => $userId,
            'code_hash' => $hash,
            'expires_at' => now()->addMinutes(5),
        ]);

        return [
            'pairing_id' => $pairing->id,
            'code' => $code,
            'expires_at' => $pairing->expires_at->toIso8601String(),
        ];
    }

    /**
     * Consome o código uma única vez e regista o agente.
     * A credencial original é devolvida apenas uma vez.
     */
    public function pair(string $code, array $data): array
    {
        $code = strtoupper(trim($code));
        $hash = hash('sha256', $code);

        return DB::connection('landlord')->transaction(function () use ($hash, $data) {
            $pairing = PrintPairingCode::where('code_hash', $hash)
                ->lockForUpdate()
                ->first();

            if (!$pairing || !$pairing->isUsable()) {
                throw ValidationException::withMessages([
                    'code' => 'Código inválido, expirado ou já utilizado.',
                ]);
            }

            $empresa = \App\Models\Empresa::on('landlord')
                ->find($pairing->empresa_id);

            if (!$empresa || $empresa->status !== 'ativo') {
                throw ValidationException::withMessages([
                    'code' => 'A empresa associada não está activa.',
                ]);
            }

            $credential = 'fja_' . bin2hex(random_bytes(32));

            $agent = PrintAgent::create([
                'empresa_id' => $pairing->empresa_id,
                'name' => $data['name'],
                'hostname' => $data['hostname'] ?? null,
                'platform' => $data['platform'],
                'architecture' => $data['architecture'] ?? null,
                'agent_version' => $data['agent_version'] ?? null,
                'credential_hash' => hash('sha256', $credential),
                'status' => 'active',
                'capabilities' => $data['capabilities'] ?? [],
                'metadata' => $data['metadata'] ?? [],
                'paired_at' => now(),
                'last_seen_at' => now(),
            ]);

            $pairing->update([
                'consumed_at' => now(),
                'agent_id' => $agent->id,
            ]);

            return [
                'agent' => $agent,
                'credential' => $credential,
            ];
        }, 3);
    }
}
