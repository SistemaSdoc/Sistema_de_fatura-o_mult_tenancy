<?php

namespace App\Console\Commands;

use App\Models\Empresa;
use App\Services\Printing\PrintPairingService;
use Illuminate\Console\Command;

class GeneratePrintAgentPairingCode extends Command
{
    protected $signature = 'print-agent:pair {tenant : UUID ou subdomínio da empresa}';

    protected $description = 'Gera um código temporário para emparelhar um agente local de impressão';

    public function handle(PrintPairingService $pairingService): int
    {
        $tenant = trim((string) $this->argument('tenant'));

        $empresa = Empresa::on('landlord')
            ->where('id', $tenant)
            ->orWhere('subdomain', $tenant)
            ->first();

        if (!$empresa) {
            $this->error("Empresa '{$tenant}' não encontrada no landlord.");
            return self::FAILURE;
        }

        if ($empresa->status !== 'ativo') {
            $this->error("A empresa '{$empresa->nome}' não está activa.");
            return self::FAILURE;
        }

        try {
            $pairing = $pairingService->createCode(
                (string) $empresa->id
            );
        } catch (\Throwable $e) {
            report($e);
            $this->error('Não foi possível gerar o código de emparelhamento.');
            return self::FAILURE;
        }

        $this->newLine();
        $this->info('CÓDIGO DE EMPARELHAMENTO GERADO');
        $this->line('Empresa: ' . $empresa->nome);
        $this->line('Subdomínio: ' . $empresa->subdomain);
        $this->line('Código: ' . $pairing['code']);
        $this->line('Válido até: ' . $pairing['expires_at']);
        $this->warn('Utilização única. Validade de 5 minutos.');
        $this->newLine();

        return self::SUCCESS;
    }
}
