<?php

namespace App\Http\Controllers;

use App\Models\Empresa;
use App\Models\Shared\Cliente as SharedCliente;
use App\Models\Shared\DocumentoFiscal as SharedDocumentoFiscal;
use App\Models\Shared\EmpresaMensagem;
use App\Models\Shared\Pagamento as SharedPagamento;
use App\Models\Shared\User as SharedUser;
use App\Models\Plano;
use App\Models\Subscricao;
use App\Models\Tenant\Cliente as TenantCliente;
use App\Models\Tenant\DocumentoFiscal as TenantDocumentoFiscal;
use App\Models\Tenant\Pagamento as TenantPagamento;
use App\Models\Tenant\User as TenantUser;
use App\Services\SubscricaoService;
use App\Services\AuditLogger;
use App\Services\NotificacaoService;
use Illuminate\Support\Facades\Hash;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Str;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\Facades\Schema;

class EmpresaController extends Controller
{
    private const IVA_PADRAO_DEFAULT = 14.0;

    /* ================================================================
     | LOGS VISUAIS
     | ================================================================ */
    private function logPretty(string $step, string $message, string $status = 'info'): void
    {
        $emoji = match ($status) {
            'success' => '✅',
            'error'   => '❌',
            'warning' => '⚠️',
            default   => 'ℹ️',
        };

        Log::channel('single')->info(sprintf(
            "[%s %s] %s",
            $emoji,
            str_pad($step, 12, ' ', STR_PAD_BOTH),
            $message
        ));
    }

    /* ================================================================
     | ARTE ASCII: FATURAJA
     | ================================================================ */
    private function getFaturajaAscii(): string
    {
        return "\033[38;5;18m
╔════════════════════════════════════════════════════╗
║                                                    ║
\033[38;5;208m
║   ███████╗ █████╗ ████████╗██╗   ██╗██████╗  █████╗   ║
║   ██╔════╝██╔══██╗╚══██╔══╝██║   ██║██╔══██╗██╔══██╗  ║
║   █████╗  ███████║   ██║   ██║   ██║██████╔╝███████║  ║
║   ██╔══╝  ██╔══██║   ██║   ██║   ██║██╔══██╗██╔══██║  ║
║   ██║     ██║  ██║   ██║   ╚██████╔╝██║  ██║██║  ██║  ║
║   ╚═╝     ╚═╝  ╚═╝   ╚═╝    ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝  ║
\033[38;5;18m
║                    TENANT SYSTEM                   ║
║                                                    ║
╚════════════════════════════════════════════════════╝
\033[0m";
    }

    /* ================================================================
     | ARTE ASCII: SDOCA
     | ================================================================ */
    private function getSdocAscii(): string
    {
        return <<<SDOCA
╔══════════════════════════════════════════════════════════════════════════╗
║                              ★  SDOCA  ★                                ║
║                                                                          ║
║   ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░     ║
║   ░                                                                    ░ ║
║   ░     ███████╗ ██████╗   ██████╗  ██████╗  █████╗                     ░ ║
║   ░     ██╔════╝ ██╔-══██╗ ██╔═██╗ ██╔       ██╔══██╗                    ░║
║   ░     ███████╗ ██║   ██║ ██║ ██║ ██║       ███████║                    ░║
║   ░     ╚════██║ ██║   ██║ ██║ ██║ ██║       ██╔══██║                    ░║
║   ░     ███████║ ██████╔╝  ██████╔ ██████    ██║  ██║                    ░║
║   ░     ╚══════╝ ╚═════╝   ╚═════╝  ╚═════╝  ╚═╝  ╚═╝                    ░║
║   ░                                                                    ░ ║
║   ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░     ║
║                                                                          ║
║   🏷️  SDOCA – Plataforma de Documentação Fiscal e Cadastro de Empresas   ║
║   🔒  Segurança multi‑tenant | Isolamento por base de dados              ║
║   ⚡  Rápida, intuitiva e em conformidade com a legislação angolana      ║
╚══════════════════════════════════════════════════════════════════════════╝
SDOCA;
    }

    /* ================================================================
     | ARTE ASCII: PRÉDIO MULTI-TENANT
     | ================================================================ */
    private function getBuildingAscii(string $subdomain, string $dbName, string $adminEmail, ?string $modo = 'colectivo'): string
    {
        $modo = $modo ?? 'colectivo';

        $modoLabel = $modo === 'colectivo'
            ? '🔄 Multi-Tenant (Colectivo)'
            : '🏢 Single-Tenant (Singular)';

        return <<<BUILDING
╔══════════════════════════════════════════════════════════════════════════╗
║                 🏢  PRÉDIO MULTI‑TENANT (Apartamentos)  🏢              ║
║                                                                          ║
║                           ┌─────────────────┐                            ║
║                        ┌──┤  🪟  4º andar    ├──┐                         ║
║                        │  │  (futuro)       │  │                         ║
║                        │  └─────────────────┘  │                         ║
║                        │  ┌─────────────────┐  │                         ║
║                        ├──┤  🪟  3º andar    ├──┤                         ║
║                        │  │  (futuro)       │  │                         ║
║                        │  └─────────────────┘  │                         ║
║                        │  ┌─────────────────┐  │                         ║
║                        ├──┤  🪟  2º andar    ├──┤                         ║
║                        │  │  (futuro)       │  │                         ║
║                        │  └─────────────────┘  │                         ║
║                        │  ┌─────────────────┐  │                         ║
║                        └──┤  🪟  1º andar    ├──┘                         ║
║                           │  Empresa: {$subdomain} │
║                           │  🗄️  {$dbName}  │
║                           │  {$modoLabel} │
║                           └─────────────────┘                            ║
║                                  ┌┴┴┴┴┴┐                                 ║
║                                  │ 🏢    Landlord (Central)             ║
║                                  │ 🗄️  │  Base de dados master           ║
║                                  │ 🌐  │  Gerencia subdomínios           ║
║                                  └─────┘                                 ║
║                                                                          ║
║   🔐  Isolamento total entre apartamentos (tenants)                     ║
║   🌍  Cada empresa tem subdomínio próprio (ex: {$subdomain}.faturaja.sdoca.it.com) ║
║   👤  Administrador: {$adminEmail}                                       ║
║   🚀  Escala horizontal – novos apartamentos sem afetar os existentes   ║
╚══════════════════════════════════════════════════════════════════════════╝
BUILDING;
    }

    /* ================================================================
     | 1. LISTAGEM (landlord)
     | ================================================================ */
    public function index()
    {
        $empresas = Empresa::on('landlord')->get();

        return response()->json([
            'success' => true,
            'data'    => $empresas,
        ], 200);
    }

    /* ================================================================
     | 2. UPLOAD TEMPORÁRIO DE LOGO
     | ================================================================ */
    public function uploadTempLogo(Request $request)
    {
        $this->logPretty('UPLOAD', 'Iniciando upload temporário do logo', 'info');

        try {
            $request->validate([
                'logo' => 'required|image|mimes:jpeg,png,jpg,gif|max:2048',
            ]);

            $file = $request->file('logo');
            $filename = 'temp_' . uniqid() . '.' . $file->getClientOriginalExtension();
            $path = $file->storeAs('temp_logos', $filename, 'public');

            $this->logPretty('UPLOAD', "Logo temporário salvo em: {$path}", 'success');

            return response()->json([
                'success'  => true,
                'logo_url' => $path,
                'message'  => 'Upload temporário realizado com sucesso',
            ]);
        } catch (\Throwable $e) {
            $this->logPretty('UPLOAD', "Erro: {$e->getMessage()}", 'error');
            return response()->json([
                'success' => false,
                'message' => 'Falha ao fazer upload: ' . $e->getMessage(),
            ], 500);
        }
    }

    /* ================================================================
     | Helper: executar migrations com log
     | ================================================================ */
    private function executarMigracoesComLog(string $database, string $relativePath): int
    {
        $fullPath = database_path($relativePath);
        $this->logPretty('MIGRATE', "Executando migrations para {$database} (path: {$fullPath})", 'info');

        if (!is_dir($fullPath)) {
            $this->logPretty('MIGRATE', "Diretório não encontrado: {$fullPath}", 'error');
            throw new \Exception("Diretório de migrations não encontrado: {$fullPath}");
        }

        $files = glob($fullPath . '/*.php');
        $this->logPretty('MIGRATE', "Encontradas " . count($files) . " migrações", 'info');

        $artisanPath = "database/{$relativePath}";

        $exitCode = Artisan::call('migrate', [
            '--database' => $database,
            '--path'     => $artisanPath,
            '--force'    => true,
        ]);

        $output = Artisan::output();
        $this->logPretty('MIGRATE', "Exit code: {$exitCode}", $exitCode === 0 ? 'success' : 'error');
        $this->logPretty('MIGRATE', "Output do Artisan:\n" . $output, 'info');

        return $exitCode;
    }

    /* ================================================================
     | 3. CRIAR EMPRESA — ATÓMICO
     | ================================================================ */
    public function store(Request $request)
    {
        Log::channel('single')->info("\n" . $this->getFaturajaAscii() . "\n");
        Log::channel('single')->info("\n" . $this->getSdocAscii() . "\n");
        $this->logPretty('INÍCIO', "Criando nova empresa: \"{$request->nome}\" (admin: {$request->admin_email})", 'info');

        $validated = $request->validate([
            'nome'           => 'required|string|max:255',
            'nif'            => 'required|digits:10|unique:landlord.empresas,nif',
            'email'          => 'required|email|unique:landlord.empresas,email',
            'telefone'       => 'required|string|max:20',
            'endereco'       => 'required|string|max:500',
            'regime_fiscal'  => 'required|in:simplificado,geral',
            'sujeito_iva'    => 'required|boolean',
            'is_seguradora'  => 'sometimes|boolean',
            'iva_padrao'     => 'nullable|numeric|min:0|max:100',
            'nome_banco'     => 'nullable|string|max:255',
            'numero_conta'   => 'nullable|string|max:50|unique:landlord.empresas,numero_conta',
            'iban'           => 'nullable|string|max:34|unique:landlord.empresas,iban',
            'logo'           => 'required|string|max:255',
            'subdomain'      => [
                'required',
                'string',
                'max:100',
                'regex:/^[a-z0-9][a-z0-9-]*[a-z0-9]$/',
                'unique:landlord.empresas,subdomain',
            ],
            'modo'           => 'required|in:colectivo,singular',
            'admin_name'     => 'required|string|max:255',
            'admin_email'    => 'required|email',
            'admin_password' => 'required|string|min:8',
            'plano_id'       => 'nullable|uuid|exists:landlord.planos,id',
        ]);

        $this->logPretty('1/6', 'Validação aprovada', 'success');

        // ============================================================
        // DECIDIR PLANO ANTES DE CRIAR EMPRESA
        // ============================================================
        $skipExperimentalAnterior = SubscricaoService::$skipExperimental;

        $plano = null;
        $temPlano = !empty($validated['plano_id']);

        if ($temPlano) {
            $plano = Plano::on('landlord')->find($validated['plano_id']);
            if (!$plano) {
                return response()->json([
                    'success' => false,
                    'message' => 'Plano selecionado não existe.',
                ], 422);
            }
            $this->logPretty('PLANO', "Plano selecionado: {$plano->nome} (valor: {$plano->valor_mensal} Kz)", 'info');
        } else {
            $this->logPretty('PLANO', 'Sem plano — Experimental será aplicado automaticamente', 'info');
        }

        // ============================================================
        // VARIÁVEIS PARA CLEANUP EM CASO DE ERRO
        // ============================================================
        $empresa = null;
        $admin = null;
        $databaseCriada = false;
        $landlordCommitConfirmado = false;
        $sharedCommitConfirmado = ($request->modo === 'singular');
        $logoMoved = false;
        $logoOriginalPath = null;
        $logoNovoPath = null;

        // Geração segura do nome da base de dados
        $dbNameBase = 'empresa_' . Str::slug($request->nome, '_');
        $dbName = $dbNameBase;
        $counter = 1;

        while (true) {
            $databaseResult = DB::connection('landlord')->selectOne(
                'CALL faturaja_landlord.sp_tenant_database_exists(?)',
                [$dbName]
            );

            $databaseExiste = (bool) ($databaseResult->database_exists ?? false);

            $nomeAssociado = Empresa::on('landlord')
                ->where('db_name', $dbName)
                ->exists();

            if (!$databaseExiste && !$nomeAssociado) {
                break;
            }

            $dbName = $dbNameBase . '_' . $counter;
            $counter++;
        }

        try {
            // ============================================================
            // ABRIR TRANSAÇÃO NO LANDLORD
            // ============================================================
            DB::connection('landlord')->beginTransaction();

            // Configurar a flag antes do Observer de Empresa::create().
            SubscricaoService::$skipExperimental = $temPlano;

            // Criar empresa
            $empresa = Empresa::on('landlord')->create([
                'id'            => Str::uuid(),
                'nome'          => $request->nome,
                'nif'           => $request->nif,
                'email'         => $request->email,
                'telefone'      => $request->telefone,
                'endereco'      => $request->endereco,
                'db_name'       => $dbName,
                'subdomain'     => $request->subdomain,
                'modo'          => $request->modo,
                'regime_fiscal' => $request->regime_fiscal,
                'sujeito_iva'   => $request->sujeito_iva,
                'is_seguradora' => $request->boolean('is_seguradora'),
                'iva_padrao'    => $request->regime_fiscal === 'simplificado'
                    ? 0.0
                    : (float) ($request->iva_padrao ?? self::IVA_PADRAO_DEFAULT),
                'nome_banco'    => $request->nome_banco,
                'numero_conta'  => $request->numero_conta,
                'iban'          => $request->iban,
                'logo'          => $request->logo,
                'status'        => 'ativo',
                'data_registro' => now(),
            ]);

            $this->logPretty('2/6', "Empresa inserida (ID: {$empresa->id})", 'success');

            // ============================================================
            // MODO SINGULAR: BANCO DEDICADO + MIGRATIONS TENANT
            // ============================================================
            if ($request->modo === 'singular') {
                // O CREATE DATABASE provoca implicit commit no MySQL.
                // Confirmar a empresa antes de executar o DDL.
                DB::connection('landlord')->commit();
                $this->logPretty(
                    'COMMIT',
                    'Registo inicial da empresa confirmado antes do provisionamento tenant',
                    'success'
                );

                // Restaurar o estado anterior após executar o Observer.
                SubscricaoService::$skipExperimental = $skipExperimentalAnterior;

                DB::connection('landlord')->statement(
                    'CALL faturaja_landlord.sp_create_tenant_database(?)',
                    [$empresa->db_name]
                );
                $databaseCriada = true;
                $this->logPretty('3/6', "Base de dados criada: {$empresa->db_name}", 'success');

                $this->configurarTenantConnection($empresa->db_name);
                $this->logPretty('4/6', 'Conexão tenant configurada', 'success');

                $exitCode = $this->executarMigracoesComLog('tenant', 'migrations/tenant');
                if ($exitCode !== 0) {
                    throw new \Exception('Erro ao executar migrations do tenant. Código: ' . $exitCode);
                }
                $this->logPretty('5/6', 'Migrations do tenant executadas', 'success');

                $admin = \App\Models\Tenant\User::create([
                    'id'                => (string) Str::uuid(),
                    'name'              => $request->admin_name,
                    'email'             => $request->admin_email,
                    'password'          => Hash::make($request->admin_password),
                    'role'              => 'admin',
                    'ativo'             => true,
                    'email_verified_at' => now(),
                ]);

                $this->logPretty('6/6', "Admin criado no tenant: {$admin->email}", 'success');
            }
            // ============================================================
            // MODO COLECTIVO: SHARED
            // ============================================================
            else {
                try {
                    $tabelaExiste = DB::connection('shared')->table('users')->exists();
                } catch (\Exception $e) {
                    $tabelaExiste = false;
                    $this->logPretty('3/6', 'Tabela users não existe no shared', 'info');
                }

                if (!$tabelaExiste) {
                    $this->logPretty('3/6', 'Rodando migrations do shared', 'info');
                    $exitCode = $this->executarMigracoesComLog('shared', 'migrations/shared');
                    if ($exitCode !== 0) {
                        throw new \Exception('Erro ao executar migrations do shared. Código: ' . $exitCode);
                    }
                    $this->logPretty('4/6', 'Migrations do shared executadas', 'success');
                } else {
                    $this->logPretty('3/6', 'Migrations do shared já executadas', 'info');
                }

                // Transação no shared
                DB::connection('shared')->beginTransaction();

                $admin = \App\Models\Shared\User::create([
                    'id'        => (string) Str::uuid(),
                    'tenant_id' => $empresa->id,
                    'name'      => $request->admin_name,
                    'email'     => $request->admin_email,
                    'password'  => Hash::make($request->admin_password),
                    'role'      => 'admin',
                ]);

                $this->logPretty('5/6', "Admin criado no shared: {$admin->email}", 'success');

                try {
                    DB::connection('shared')->table('user_t')->insert([
                        'id'         => (string) Str::uuid(),
                        'user_id'    => $admin->id,
                        'tenant_id'  => $empresa->id,
                        'role'       => 'admin',
                        'ativo'      => true,
                        'created_at' => now(),
                        'updated_at' => now(),
                    ]);
                    $this->logPretty('6/6', 'Admin relacionado ao tenant', 'success');
                } catch (\Exception $e) {
                    // tabela opcional — não aborta
                    $this->logPretty('6/6', 'Relacionamento não criado (tabela opcional)', 'warning');
                }
            }

            // ============================================================
            // SUBSCRIÇÃO
            // ============================================================
            if ($temPlano && $plano) {
                if ($plano->valor_mensal == 0) {
                    $subscricao = SubscricaoService::criarComPlano(
                        $empresa,
                        $plano,
                        auth('landlord_api')->id(),
                        'gratuito'
                    );
                    if ($subscricao) {
                        $this->logPretty('7/7', "Subscrição GRATUITA criada: {$plano->nome} (ID: {$subscricao->id})", 'success');
                    }
                } else {
                    $this->logPretty('7/7', "Plano PAGO ({$plano->nome}) — subscrição aguarda confirmação de pagamento.", 'info');
                }
            } else {
                $subscricao = SubscricaoService::atribuirExperimentalSeNaoTiver(
                    $empresa,
                    auth('landlord_api')->id()
                );
                if ($subscricao) {
                    $this->logPretty('7/7', "Experimental aplicado automaticamente (ID: {$subscricao->id})", 'success');
                } else {
                    $this->logPretty('7/7', 'Sem plano e Experimental indisponível.', 'warning');
                }
            }

            // ============================================================
            // LOGO — antes do commit
            // ============================================================
            if (str_starts_with($empresa->logo, 'temp_logos/')) {
                $extension = pathinfo($empresa->logo, PATHINFO_EXTENSION) ?: 'png';
                $newLogoName = 'logos/logo_' . $empresa->id . '_' . time() . '.' . $extension;

                if (Storage::disk('public')->exists($empresa->logo)) {
                    $logoOriginalPath = $empresa->logo;
                    $logoNovoPath = $newLogoName;

                    Storage::disk('public')->move($empresa->logo, $newLogoName);
                    $logoMoved = true;

                    $empresa->update(['logo' => $newLogoName]);
                    $this->logPretty('EXTRA', "Logo movido para: {$newLogoName}", 'success');
                } else {
                    $this->logPretty('EXTRA', "Logo temporário não encontrado: {$empresa->logo}", 'warning');
                }
            }

            // ============================================================
            // COMMIT
            // ============================================================
            if ($request->modo !== 'singular') {
                DB::connection('shared')->commit();
            }
            DB::connection('landlord')->commit();

            // Log final
            $building = $this->getBuildingAscii(
                $empresa->subdomain,
                $empresa->db_name,
                $admin->email,
                $empresa->modo ?? 'colectivo'
            );
            Log::channel('single')->info("\n" . $building . "\n");

            // Auditoria
            AuditLogger::log('Empresa Criada', '🏢', [
                'area' => 'Administração',
                'detalhes' => [
                    'empresa_id'   => $empresa->id,
                    'empresa_nome' => $empresa->nome,
                    'subdomain'    => $empresa->subdomain,
                    'modo'         => $empresa->modo,
                    'nif'          => $empresa->nif,
                    'admin_email'  => $admin->email,
                ],
            ]);

            // Notificações
            $landlordAtual = auth('landlord_api')->user();

            if ($landlordAtual) {
                NotificacaoService::enviar(
                    userId: $landlordAtual->id,
                    titulo: "Empresa \"{$empresa->nome}\" criada",
                    mensagem: 'A empresa foi registada com sucesso na plataforma.',
                    tipo: 'success',
                    tipoEvento: 'empresa_criada',
                    dados: [
                        'Empresa'    => $empresa->nome,
                        'NIF'        => $empresa->nif,
                        'Subdomínio' => $empresa->subdomain,
                        'Admin'      => $admin->email,
                    ],
                    url: '/dashboard',
                    empresaId: $empresa->id,
                );
            }

            NotificacaoService::enviarParaSuperAdmins(
                titulo: "Nova empresa: {$empresa->nome}",
                mensagem: 'Uma nova empresa foi criada na plataforma.',
                tipo: 'info',
                tipoEvento: 'empresa_criada_admin',
                dados: [
                    'Empresa'    => $empresa->nome,
                    'NIF'        => $empresa->nif,
                    'Subdomínio' => $empresa->subdomain,
                    'Admin'      => $admin->email,
                    'Modo'       => $empresa->modo,
                ],
                url: "/landlord/dashboard/empresas/{$empresa->id}",
                empresaId: $empresa->id,
            );

            return response()->json([
                'success' => true,
                'message' => 'Empresa criada com sucesso!',
                'empresa' => $empresa->fresh(),
                'admin'   => $admin->only(['name', 'email']),
                'modo'    => $empresa->modo,
            ], 201);
        } catch (\Throwable $e) {
            // Garantir que a flag é limpa mesmo em erro
            SubscricaoService::$skipExperimental = false;

            $this->logPretty('ERRO', "Falha na criação: {$e->getMessage()}", 'error');
            Log::error('[EMPRESA::store] Erro — abortando missão', [
                'erro'            => $e->getMessage(),
                'trace'           => $e->getTraceAsString(),
                'empresa_id'      => $empresa?->id,
                'database_criada' => $databaseCriada,
                'logo_moved'      => $logoMoved,
            ]);

            // ============================================================
            // ROLLBACK
            // ============================================================

            // 1. Rollback transação shared
            try {
                if ($request->modo !== 'singular') {
                    DB::connection('shared')->rollBack();
                    $this->logPretty('ROLLBACK', 'Transação shared revertida', 'warning');
                }
            } catch (\Throwable $rb) {
                Log::error('[EMPRESA::store] Erro rollback shared', ['erro' => $rb->getMessage()]);
            }

            // 2. Rollback transação landlord
            try {
                DB::connection('landlord')->rollBack();
                $this->logPretty('ROLLBACK', 'Transação landlord revertida', 'warning');
            } catch (\Throwable $rb) {
                Log::error('[EMPRESA::store] Erro rollback landlord', ['erro' => $rb->getMessage()]);
            }

            // 3. Remover ficheiro de logo
            if ($logoMoved && $logoNovoPath) {
                try {
                    if (Storage::disk('public')->exists($logoNovoPath)) {
                        Storage::disk('public')->delete($logoNovoPath);
                        $this->logPretty('ROLLBACK', 'Logo novo removido', 'warning');
                    }
                    if ($logoOriginalPath && !Storage::disk('public')->exists($logoOriginalPath)) {
                        Storage::disk('public')->move($logoNovoPath, $logoOriginalPath);
                    }
                } catch (\Throwable $logoErr) {
                    Log::error('[EMPRESA::store] Erro ao reverter logo', ['erro' => $logoErr->getMessage()]);
                }
            }

            // 4. Dropar base de dados
            if ($databaseCriada && $empresa?->db_name) {
                try {
                    DB::connection('landlord')->statement("DROP DATABASE IF EXISTS `{$empresa->db_name}`");
                    $this->logPretty('ROLLBACK', "Base de dados removida: {$empresa->db_name}", 'warning');
                } catch (\Throwable $dropErr) {
                    Log::error('[EMPRESA::store] Erro ao dropar base', ['erro' => $dropErr->getMessage()]);
                }
            }

            // 5. Cleanup defensivo
            if ($empresa?->id) {
                try {
                    $existe = Empresa::on('landlord')->find($empresa->id);
                    if ($existe) {
                        $existe->forceDelete();
                        $this->logPretty('ROLLBACK', 'Empresa removida (cleanup defensivo)', 'warning');
                    }
                } catch (\Throwable $cleanErr) {
                    Log::error('[EMPRESA::store] Erro cleanup empresa', ['erro' => $cleanErr->getMessage()]);
                }
            }

            return response()->json([
                'success' => false,
                'message' => 'Não foi possível criar a empresa. Nada foi criado — pode tentar novamente.',
                'erro'    => config('app.debug') ? $e->getMessage() : null,
            ], 500);
        }
    }

    /* ================================================================
     | 4. CONFIGURAR CONEXÃO TENANT
     | ================================================================ */
    private function configurarTenantConnection(string $database): void
    {
        config(['database.connections.tenant.database' => $database]);

        if (app()->environment('local', 'testing')) {
            DB::purge('tenant');
            DB::reconnect('tenant');
        }
    }

    /* ================================================================
     | 5. MOSTRAR EMPRESA POR ID (landlord)
     | ================================================================ */
    public function show(Empresa $empresa)
    {
        $detalhes = $this->montarDetalhesEmpresa($empresa);

        return response()->json([
            'success' => true,
            'data'    => array_merge($empresa->toArray(), [
                'detalhes' => $detalhes,
            ]),
        ], 200);
    }

    public function enviarMensagem(Request $request, Empresa $empresa)
    {
        $validated = $request->validate([
            'mensagem' => 'required|string|min:2|max:2000',
        ]);

        $landlordUser = auth('landlord_api')->user() ?? auth('landlord')->user();

        $mensagem = EmpresaMensagem::on('landlord')->create([
            'empresa_id'      => $empresa->id,
            'remetente_id'    => $landlordUser?->id,
            'remetente_tipo'  => 'landlord',
            'remetente_nome'  => $landlordUser?->name ?? 'Landlord',
            'remetente_email' => $landlordUser?->email,
            'mensagem'        => $validated['mensagem'],
            'lida'            => false,
        ]);

        NotificacaoService::enviarParaSuperAdmins(
            titulo: "Mensagem enviada para {$empresa->nome}",
            mensagem: "Foi enviada uma nova mensagem para a empresa {$empresa->nome}.",
            tipo: 'info',
            tipoEvento: 'mensagem_enviada',
            dados: [
                'Empresa'   => $empresa->nome,
                'Remetente' => $landlordUser?->name ?? 'Landlord',
            ],
            url: "/landlord/dashboard/empresas/{$empresa->id}",
            empresaId: $empresa->id,
        );

        return response()->json([
            'success' => true,
            'message' => 'Mensagem enviada com sucesso.',
            'data'    => $mensagem,
        ], 201);
    }

    private function montarDetalhesEmpresa(Empresa $empresa): array
    {
        $isSingular = ($empresa->modo ?? 'colectivo') === 'singular';

        if ($isSingular && !$empresa->bancoExiste()) {
            return [
                'resumo' => [
                    'total_documentos'    => 0,
                    'total_faturacao'     => 0,
                    'total_recebido'      => 0,
                    'saldo_pendente'      => 0,
                    'total_clientes'      => 0,
                    'total_utilizadores'  => 0,
                    'documentos_por_tipo' => [],
                ],
                'documentos' => [
                    'total'    => 0,
                    'tipos'    => ['FT', 'FR', 'FP', 'FA', 'NC', 'ND', 'RC', 'RG', 'RE'],
                    'recentes' => [],
                ],
                'mensagens' => [],
                'alerta'    => 'A base de dados tenant desta empresa não foi encontrada.',
            ];
        }

        if ($isSingular) {
            $empresa->conectar();

            $documentosQuery = TenantDocumentoFiscal::query();
            $clientesQuery   = TenantCliente::query();
            $usuariosQuery   = TenantUser::query();
            $pagamentosQuery = TenantPagamento::query();
        } else {
            $documentosQuery = SharedDocumentoFiscal::query()->where('tenant_id', $empresa->id);
            $clientesQuery   = SharedCliente::query()->where('tenant_id', $empresa->id);
            $usuariosQuery   = SharedUser::query()->where('tenant_id', $empresa->id);
            $pagamentosQuery = SharedPagamento::query()->where('tenant_id', $empresa->id);
        }

        $tiposFaturacao = ['FT', 'FR', 'RC', 'RG'];
        $tiposTodos     = ['FT', 'FR', 'FP', 'FA', 'NC', 'ND', 'RC', 'RG', 'RE'];

        $documentosBase      = clone $documentosQuery;
        $documentosFaturacao = (clone $documentosQuery)
            ->whereIn('tipo_documento', $tiposFaturacao)
            ->where('estado', '!=', 'cancelado');

        $totalDocumentos = (clone $documentosBase)->count();
        $totalFaturacao  = (float) $documentosFaturacao->sum('total_liquido');
        $totalRecebido   = $this->calcularTotalRecebido($empresa, $isSingular);
        $totalClientes   = (clone $clientesQuery)->count();
        $totalUsuarios   = (clone $usuariosQuery)->count();

        $documentosPorTipo = (clone $documentosBase)
            ->select('tipo_documento', DB::raw('COUNT(*) as total'))
            ->groupBy('tipo_documento')
            ->orderBy('tipo_documento')
            ->get()
            ->map(fn ($item) => [
                'tipo'  => $item->tipo_documento,
                'total' => (int) $item->total,
            ])
            ->values();

        $documentosRecentes = (clone $documentosBase)
            ->orderByDesc('data_emissao')
            ->orderByDesc('created_at')
            ->limit(10)
            ->get()
            ->map(function ($documento) {
                return [
                    'id'               => $documento->id,
                    'numero_documento' => $documento->numero_documento,
                    'tipo_documento'   => $documento->tipo_documento,
                    'estado'           => $documento->estado,
                    'total_liquido'    => (float) $documento->total_liquido,
                    'data_emissao'     => optional($documento->data_emissao)->toDateString(),
                    'hora_emissao'     => $documento->hora_emissao,
                    'cliente_nome'     => $documento->cliente_nome,
                    'cliente_nif'      => $documento->cliente_nif,
                ];
            });

        $mensagens = EmpresaMensagem::on('landlord')
            ->where('empresa_id', $empresa->id)
            ->orderByDesc('created_at')
            ->limit(20)
            ->get()
            ->map(function ($mensagem) {
                return [
                    'id'              => $mensagem->id,
                    'mensagem'        => $mensagem->mensagem,
                    'remetente_tipo'  => $mensagem->remetente_tipo,
                    'remetente_nome'  => $mensagem->remetente_nome,
                    'remetente_email' => $mensagem->remetente_email,
                    'lida'            => (bool) $mensagem->lida,
                    'created_at'      => optional($mensagem->created_at)?->toIso8601String(),
                ];
            });

        return [
            'resumo' => [
                'total_documentos'    => $totalDocumentos,
                'total_faturacao'     => $totalFaturacao,
                'total_recebido'      => $totalRecebido,
                'saldo_pendente'      => max(0, $totalFaturacao - $totalRecebido),
                'total_clientes'      => $totalClientes,
                'total_utilizadores'  => $totalUsuarios,
                'documentos_por_tipo' => $documentosPorTipo,
            ],
            'documentos' => [
                'total'    => $totalDocumentos,
                'tipos'    => $tiposTodos,
                'recentes' => $documentosRecentes,
            ],
            'mensagens' => $mensagens,
        ];
    }

    private function calcularTotalRecebido(Empresa $empresa, bool $isSingular): float
    {
        $connection = $isSingular ? 'tenant' : 'shared';

        if (!Schema::connection($connection)->hasTable('documentos_fiscais')) {
            return 0.0;
        }

        $query = $isSingular
            ? TenantDocumentoFiscal::query()
            : SharedDocumentoFiscal::query()->where('tenant_id', $empresa->id);

        return (float) $query
            ->whereIn('tipo_documento', ['FR', 'RC', 'RG', 'RE'])
            ->where('estado', '!=', 'cancelado')
            ->sum(DB::raw("CASE WHEN tipo_documento = 'RE' THEN -total_liquido ELSE total_liquido END"));
    }

    /* ================================================================
     | 6. MOSTRAR PRÓPRIA EMPRESA (tenant autenticado)
     | ================================================================ */
    public function showSelf(Request $request)
    {
        $empresa = $request->attributes->get('current_empresa');

        if (!$empresa) {
            return response()->json([
                'success' => false,
                'message' => 'Empresa não identificada.',
            ], 400);
        }

        return response()->json([
            'success' => true,
            'data'    => $empresa,
        ], 200);
    }

    public function configuracoesFiscais(Request $request)
    {
        $empresa = $request->attributes->get('current_empresa');

        if (!$empresa) {
            return response()->json([
                'success' => false,
                'message' => 'Empresa não identificada.',
            ], 400);
        }

        return response()->json([
            'success' => true,
            'configuracoes' => [
                'serie_padrao_fatura' => 'FT',
                'regime_fiscal'       => $empresa->regime_fiscal ?? 'simplificado',
                'sujeito_iva'         => (bool) $empresa->sujeito_iva,
                'is_seguradora'       => (bool) $empresa->is_seguradora,
            ],
        ], 200);
    }

    public function mensagensEmpresa(Request $request)
    {
        $empresa = $request->attributes->get('current_empresa');

        if (!$empresa) {
            return response()->json([
                'success' => false,
                'message' => 'Empresa não identificada.',
            ], 400);
        }

        try {
            $mensagens = EmpresaMensagem::on('landlord')
                ->where('empresa_id', $empresa->id)
                ->where('eliminada_pelo_cliente', false)
                ->orderByDesc('created_at')
                ->get()
                ->map(function ($mensagem) {
                    return [
                        'id'              => $mensagem->id,
                        'mensagem'        => $mensagem->mensagem,
                        'remetente_tipo'  => $mensagem->remetente_tipo,
                        'remetente_nome'  => $mensagem->remetente_nome,
                        'remetente_email' => $mensagem->remetente_email,
                        'lida'            => (bool) $mensagem->lida,
                        'lida_em'         => optional($mensagem->lida_em)?->toIso8601String(),
                        'created_at'      => optional($mensagem->created_at)?->toIso8601String(),
                    ];
                });

            return response()->json([
                'success' => true,
                'data' => [
                    'mensagens'  => $mensagens,
                    'nao_lidas'  => $mensagens->where('lida', false)->count(),
                ],
            ]);
        } catch (\Throwable $e) {
            Log::error('[mensagensEmpresa] Erro ao carregar mensagens', [
                'empresa_id' => $empresa->id,
                'error'      => $e->getMessage(),
            ]);

            return response()->json([
                'success' => true,
                'data' => [
                    'mensagens' => [],
                    'nao_lidas' => 0,
                ],
            ]);
        }
    }

    public function marcarMensagemComoLida(Request $request, EmpresaMensagem $mensagem)
    {
        $empresa = $request->attributes->get('current_empresa');

        if (!$empresa || $mensagem->empresa_id !== $empresa->id) {
            return response()->json([
                'success' => false,
                'message' => 'Mensagem não encontrada para esta empresa.',
            ], 404);
        }

        if (!$mensagem->lida) {
            $mensagem->update([
                'lida'    => true,
                'lida_em' => now(),
            ]);
        }

        return response()->json([
            'success' => true,
            'message' => 'Mensagem marcada como lida.',
            'data'    => $mensagem->fresh(),
        ]);
    }

    public function eliminarMensagem(Request $request, EmpresaMensagem $mensagem)
    {
        $empresa = $request->attributes->get('current_empresa');

        if (!$empresa || $mensagem->empresa_id !== $empresa->id) {
            return response()->json([
                'success' => false,
                'message' => 'Mensagem não encontrada para esta empresa.',
            ], 404);
        }

        if ($mensagem->remetente_tipo !== 'landlord') {
            return response()->json([
                'success' => false,
                'message' => 'Apenas mensagens enviadas pelo landlord podem ser eliminadas.',
            ], 403);
        }

        $mensagem->update(['eliminada_pelo_cliente' => true]);

        return response()->json([
            'success' => true,
            'message' => 'Mensagem eliminada com sucesso.',
        ]);
    }

    public function atualizarConfiguracoesFiscais(Request $request)
    {
        $empresa = $request->attributes->get('current_empresa');

        if (!$empresa) {
            return response()->json([
                'success' => false,
                'message' => 'Empresa não identificada.',
            ], 400);
        }

        $validated = $request->validate([
            'regime_fiscal' => 'sometimes|in:simplificado,geral',
            'sujeito_iva'   => 'sometimes|boolean',
            'is_seguradora' => 'sometimes|boolean',
        ]);

        if (array_key_exists('regime_fiscal', $validated)) {
            $empresa->regime_fiscal = $validated['regime_fiscal'];
        }
        if (array_key_exists('is_seguradora', $validated)) {
            $empresa->is_seguradora = $validated['is_seguradora'];
        }

        if (($empresa->regime_fiscal ?? 'geral') === 'simplificado') {
            $empresa->sujeito_iva = false;
            $empresa->iva_padrao  = 0.0;
        } else {
            $empresa->sujeito_iva = true;
        }

        $empresa->save();

        return response()->json([
            'success' => true,
            'message' => 'Configurações fiscais atualizadas com sucesso.',
            'configuracoes' => [
                'serie_padrao_fatura' => 'FT',
                'regime_fiscal'       => $empresa->regime_fiscal ?? 'simplificado',
                'sujeito_iva'         => (bool) $empresa->sujeito_iva,
                'is_seguradora'       => (bool) $empresa->is_seguradora,
            ],
        ], 200);
    }

    /* ================================================================
     | 7. UPLOAD DE LOGO (tenant autenticado)
     | ================================================================ */
    public function uploadLogo(Request $request)
    {
        $empresa = $request->attributes->get('current_empresa');

        if (!$empresa) {
            return response()->json([
                'success' => false,
                'message' => 'Empresa não identificada.',
            ], 400);
        }

        $request->validate([
            'logo' => 'required|image|mimes:jpeg,png,jpg,gif|max:2048',
        ]);

        try {
            $file = $request->file('logo');
            $filename = 'logo_' . $empresa->id . '_' . time() . '.' . $file->getClientOriginalExtension();
            $path = $file->storeAs('logos', $filename, 'public');

            if ($empresa->logo && Storage::disk('public')->exists($empresa->logo)) {
                Storage::disk('public')->delete($empresa->logo);
            }

            $empresa->update(['logo' => $path]);

            Log::info('[LOGO] Atualizado', ['empresa_id' => $empresa->id, 'path' => $path]);

            return response()->json([
                'success'  => true,
                'logo_url' => $path,
                'message'  => 'Logo atualizado com sucesso!',
            ]);
        } catch (\Throwable $e) {
            Log::error('[LOGO] Falha', ['error' => $e->getMessage()]);
            return response()->json([
                'success' => false,
                'message' => 'Falha ao fazer upload: ' . $e->getMessage(),
            ], 500);
        }
    }

    /* ================================================================
     | 8. ATUALIZAR EMPRESA (tenant autenticado)
     | ================================================================ */
    public function updateTenant(Request $request)
    {
        $empresa = $request->attributes->get('current_empresa');

        if (!$empresa) {
            return response()->json([
                'success' => false,
                'message' => 'Empresa não identificada.',
            ], 400);
        }

        if ($empresa->status === 'suspenso') {
            return response()->json([
                'success' => false,
                'message' => 'Empresa suspensa — não é possível editar os dados.',
            ], 403);
        }

        $request->validate([
            'nome'          => 'sometimes|string|max:255',
            'email'         => 'sometimes|email|unique:landlord.empresas,email,' . $empresa->id,
            'nif'           => 'sometimes|nullable|string|max:14',
            'telefone'      => 'nullable|string|max:20',
            'endereco'      => 'nullable|string|max:500',
            'nome_banco'    => 'nullable|string|max:255',
            'numero_conta'  => 'nullable|string|max:50',
            'iban'          => 'nullable|string|max:34',
            'regime_fiscal' => 'sometimes|in:simplificado,geral',
            'sujeito_iva'   => 'sometimes|boolean',
            'is_seguradora' => 'sometimes|boolean',
            'modo'          => 'sometimes|in:colectivo,singular',
        ]);

        $empresa->update($request->only([
            'nome',
            'email',
            'nif',
            'telefone',
            'endereco',
            'nome_banco',
            'numero_conta',
            'iban',
            'regime_fiscal',
            'sujeito_iva',
            'is_seguradora',
            'modo',
        ]));

        if (($empresa->regime_fiscal ?? 'geral') === 'simplificado') {
            $empresa->update([
                'sujeito_iva' => false,
                'iva_padrao'  => 0.0,
            ]);
        } elseif (!$empresa->iva_padrao) {
            $empresa->update(['iva_padrao' => self::IVA_PADRAO_DEFAULT]);
        }

        Log::info('[EMPRESA] Dados atualizados pelo tenant', [
            'empresa_id' => $empresa->id,
            'modo'       => $empresa->modo,
        ]);

        return response()->json([
            'success' => true,
            'message' => 'Empresa atualizada!',
            'data'    => $empresa->fresh(),
        ], 200);
    }

    /* ================================================================
     | 9. ATUALIZAR EMPRESA (landlord)
     | ================================================================ */
    public function update(Request $request, Empresa $empresa)
    {
        $request->validate([
            'nome'          => 'sometimes|string|max:255',
            'email'         => 'sometimes|email|unique:landlord.empresas,email,' . $empresa->id,
            'telefone'      => 'nullable|string',
            'endereco'      => 'nullable|string',
            'nome_banco'    => 'nullable|string|max:255',
            'numero_conta'  => 'nullable|string|unique:landlord.empresas,numero_conta|max:50',
            'iban'          => 'nullable|string|max:34|unique:landlord.empresas,iban',
            'logo'          => 'nullable|string|max:255',
            'status'        => 'sometimes|in:ativo,suspenso',
            'subdomain'     => 'sometimes|string|unique:landlord.empresas,subdomain,' . $empresa->id,
            'modo'          => 'sometimes|in:colectivo,singular',
            'regime_fiscal' => 'sometimes|in:simplificado,geral',
            'sujeito_iva'   => 'sometimes|boolean',
            'is_seguradora' => 'sometimes|boolean',
        ]);

        $empresa->update($request->only([
            'nome',
            'email',
            'telefone',
            'endereco',
            'status',
            'nome_banco',
            'numero_conta',
            'iban',
            'logo',
            'subdomain',
            'modo',
            'regime_fiscal',
            'sujeito_iva',
            'is_seguradora',
        ]));

        if (($empresa->regime_fiscal ?? 'geral') === 'simplificado') {
            $empresa->update([
                'sujeito_iva' => false,
                'iva_padrao'  => 0.0,
            ]);
        } elseif (!$empresa->iva_padrao) {
            $empresa->update(['iva_padrao' => self::IVA_PADRAO_DEFAULT]);
        }

        Log::info('[LANDLORD] Empresa atualizada', [
            'empresa_id' => $empresa->id,
            'modo'       => $empresa->modo,
        ]);

        return response()->json([
            'success' => true,
            'message' => 'Empresa atualizada!',
            'data'    => $empresa->fresh(),
        ], 200);
    }

    /* ================================================================
     | 10. ALTERAR PRÓPRIO STATUS (tenant autenticado)
     | ================================================================ */
    public function toggleSelfStatus(Request $request)
    {
        $empresa = $request->attributes->get('current_empresa');

        if (!$empresa) {
            return response()->json([
                'success' => false,
                'message' => 'Tenant não resolvido.',
            ], 400);
        }

        $user = $request->user();

        $statusAnterior = $empresa->status;
        $novoStatus     = $statusAnterior === 'ativo' ? 'suspenso' : 'ativo';

        $afetados = DB::connection('landlord')
            ->table('empresas')
            ->where('id', $empresa->id)
            ->where('status', $statusAnterior)
            ->update([
                'status'     => $novoStatus,
                'updated_at' => now(),
            ]);

        if ($afetados === 0) {
            return response()->json([
                'success' => false,
                'message' => 'O status foi alterado por outro utilizador.',
            ], 409);
        }

        Log::info('Empresa status alterado', [
            'empresa_id' => $empresa->id,
            'user_id'    => $user->id,
            'de'         => $statusAnterior,
            'para'       => $novoStatus,
            'modo'       => $empresa->modo,
        ]);

        $acao = $novoStatus === 'ativo' ? 'reativada' : 'suspensa';

        return response()->json([
            'success'         => true,
            'message'         => "Empresa {$acao} com sucesso.",
            'status'          => $novoStatus,
            'status_anterior' => $statusAnterior,
            'modo'            => $empresa->modo,
        ]);
    }

    /* ================================================================
     | 11. ALTERAR STATUS POR LANDLORD
     | ================================================================ */
    public function toggleStatusLandlord(Request $request, Empresa $empresa)
    {
        $statusAnterior = $empresa->status;
        $novoStatus     = $statusAnterior === 'ativo' ? 'suspenso' : 'ativo';

        $empresa->update(['status' => $novoStatus]);

        Log::info('[LANDLORD] Status de empresa alterado', [
            'empresa_id'      => $empresa->id,
            'status_anterior' => $statusAnterior,
            'status_novo'     => $novoStatus,
            'modo'            => $empresa->modo,
            'alterado_por'    => auth('landlord_api')->id(),
        ]);

        $landlordAtual = auth('landlord_api')->user();
        $acao = $novoStatus === 'ativo' ? 'reativada' : 'suspensa';
        $tipo = $novoStatus === 'ativo' ? 'success' : 'warning';

        if ($landlordAtual) {
            NotificacaoService::enviar(
                userId: $landlordAtual->id,
                titulo: "Empresa \"{$empresa->nome}\" {$acao}",
                mensagem: "O estado da empresa foi alterado para {$novoStatus}.",
                tipo: $tipo,
                tipoEvento: 'empresa_status_alterado',
                dados: [
                    'Empresa'         => $empresa->nome,
                    'Status anterior' => $statusAnterior,
                    'Status novo'     => $novoStatus,
                ],
                url: '/dashboard',
                empresaId: $empresa->id,
            );
        }

        NotificacaoService::enviarParaSuperAdmins(
            titulo: "Empresa {$acao}: {$empresa->nome}",
            mensagem: "O estado da empresa foi alterado de {$statusAnterior} para {$novoStatus}.",
            tipo: $tipo,
            tipoEvento: 'empresa_status_alterado_admin',
            dados: [
                'Empresa'         => $empresa->nome,
                'Subdomínio'      => $empresa->subdomain,
                'Status anterior' => $statusAnterior,
                'Status novo'     => $novoStatus,
            ],
            url: "/landlord/dashboard/empresas/{$empresa->id}",
            empresaId: $empresa->id,
        );

        return response()->json([
            'success' => true,
            'message' => "Empresa {$novoStatus} com sucesso.",
            'status'  => $novoStatus,
            'modo'    => $empresa->modo,
        ]);
    }
}