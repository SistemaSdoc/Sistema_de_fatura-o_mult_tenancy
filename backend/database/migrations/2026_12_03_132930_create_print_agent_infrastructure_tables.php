<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    /**
     * Todas as tabelas de controlo dos agentes ficam no landlord.
     * O sistema de tenancy próprio do FaturaJá permanece inalterado.
     */


    public function up(): void
    {
        /*
         * 1. AGENTES REGISTADOS
         */
        Schema::create('print_agents', function (Blueprint $table) {
            $table->uuid('id')->primary();

            $table->uuid('empresa_id');
            $table->foreign('empresa_id')
                ->references('id')
                ->on('empresas')
                ->cascadeOnDelete();

            $table->string('name', 120);
            $table->string('hostname', 150)->nullable();
            $table->string('platform', 30);
            $table->string('architecture', 30)->nullable();
            $table->string('agent_version', 30)->nullable();

            // Hash SHA-256 da credencial, nunca guardar o token original.
            $table->char('credential_hash', 64)->unique();

            $table->string('status', 20)->default('active');
            // active, revoked, disabled

            $table->json('capabilities')->nullable();
            $table->json('metadata')->nullable();

            $table->timestamp('paired_at')->nullable();
            $table->timestamp('last_seen_at')->nullable();
            $table->timestamp('revoked_at')->nullable();

            $table->timestamps();

            $table->index(['empresa_id', 'status']);
            $table->index(['empresa_id', 'last_seen_at']);
        });

        /*
         * 2. CÓDIGOS TEMPORÁRIOS DE PAIRING
         */
        Schema::create('print_pairing_codes', function (Blueprint $table) {
            $table->uuid('id')->primary();

            $table->uuid('empresa_id');
            $table->foreign('empresa_id')
                ->references('id')
                ->on('empresas')
                ->cascadeOnDelete();

            // Identificador do utilizador que iniciou o pairing.
            // Sem FK porque pode ser utilizador shared ou tenant.
            $table->string('created_by_user_id', 64)->nullable();

            // Guardar apenas o hash SHA-256 do código.
            $table->char('code_hash', 64)->unique();

            $table->timestamp('expires_at');
            $table->timestamp('consumed_at')->nullable();

            $table->uuid('agent_id')->nullable();
            $table->foreign('agent_id')
                ->references('id')
                ->on('print_agents')
                ->nullOnDelete();

            $table->timestamps();

            $table->index(['empresa_id', 'expires_at']);
        });

        /*
         * 3. FILA CENTRAL DE IMPRESSÃO
         */
        Schema::connection($this->connection)->create('print_jobs', function (Blueprint $table) {
            $table->uuid('id')->primary();

            $table->uuid('empresa_id');
            $table->foreign('empresa_id')
                ->references('id')
                ->on('empresas')
                ->cascadeOnDelete();

            $table->uuid('agent_id')->nullable();
            $table->foreign('agent_id')
                ->references('id')
                ->on('print_agents')
                ->nullOnDelete();

            // UUID da impressora em shared ou tenant.
            // Sem FK porque a tabela pode estar noutra base de dados.
            $table->uuid('printer_id')->nullable();

            $table->string('document_type', 50)->nullable();
            $table->string('document_id', 64)->nullable();

            // Conteúdo ESC/POS cifrado pela aplicação antes de guardar.
            $table->longText('payload_encrypted');

            $table->string('status', 20)->default('queued');
            // queued, claimed, printing, printed, failed, unknown

            $table->unsignedSmallInteger('priority')->default(5);
            $table->unsignedInteger('attempts')->default(0);
            $table->unsignedInteger('max_attempts')->default(3);

            // Evita criar o mesmo trabalho duas vezes.
            $table->char('idempotency_key', 64);

            // Controlo de concorrência e recuperação de agentes offline.
            $table->string('lease_token', 64)->nullable();
            $table->timestamp('lease_expires_at')->nullable();

            $table->timestamp('queued_at')->nullable();
            $table->timestamp('claimed_at')->nullable();
            $table->timestamp('started_at')->nullable();
            $table->timestamp('completed_at')->nullable();

            $table->string('error_code', 80)->nullable();
            $table->text('error_message')->nullable();

            $table->json('result_metadata')->nullable();

            $table->timestamps();

            $table->unique(
                ['empresa_id', 'idempotency_key'],
                'print_jobs_empresa_idempotency_unique'
            );

            $table->index(['empresa_id', 'status', 'priority']);
            $table->index(['agent_id', 'status']);
            $table->index(['status', 'lease_expires_at']);
            $table->index(['empresa_id', 'printer_id']);
        });

        /*
         * 4. HISTÓRICO E AUDITORIA
         */
        Schema::connection($this->connection)->create('print_job_logs', function (Blueprint $table) {
            $table->uuid('id')->primary();

            $table->uuid('empresa_id');
            $table->foreign('empresa_id')
                ->references('id')
                ->on('empresas')
                ->cascadeOnDelete();

            $table->uuid('job_id');
            $table->foreign('job_id')
                ->references('id')
                ->on('print_jobs')
                ->cascadeOnDelete();

            $table->uuid('agent_id')->nullable();
            $table->foreign('agent_id')
                ->references('id')
                ->on('print_agents')
                ->nullOnDelete();

            $table->string('event', 60);
            $table->text('message')->nullable();
            $table->json('metadata')->nullable();

            $table->timestamp('created_at')->useCurrent();

            $table->index(['empresa_id', 'job_id']);
            $table->index(['agent_id', 'created_at']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('print_job_logs');
        Schema::dropIfExists('print_jobs');
        Schema::dropIfExists('print_pairing_codes');
        Schema::dropIfExists('print_agents');
    }
};
