<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Database\Eloquent\Relations\HasOne;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Str;

class Empresa extends Model
{
    use HasFactory;

    protected $connection = 'landlord'; // SEMPRE landlord
    protected $table = 'empresas';
    
    public $incrementing = false;
    protected $keyType = 'string';

    protected $fillable = [
        'id', 
        'nome', 
        'nif', 
        'email', 
        'telefone', 
        'endereco',
        'db_name', 
        'regime_fiscal', 
        'sujeito_iva', 
        'is_seguradora',
        'iva_padrao',
        'nome_banco',
        'numero_conta',
        'iban',
        'logo', 
        'modo',
        'subdomain',
        'status', 
        'data_registro',
        'data_ativacao',
        'data_desativacao',
    ];

    protected $casts = [
        'sujeito_iva' => 'boolean',
        'is_seguradora' => 'boolean',
        'iva_padrao' => 'decimal:2',
        'data_registro' => 'date',
        'data_ativacao' => 'date',
        'data_desativacao' => 'date',
    ];

    protected static function boot(): void
    {
        parent::boot();

        static::creating(function ($model) {
            if (!$model->id) {
                $model->id = (string) Str::uuid();
            }
        });
    }

        public function getTaxAccountingBasis(): string
{
    return match ($this->regime_fiscal) {
        'geral' => 'FT',
        'simplificado' => 'F',
        'isento' => 'F',
        default => 'FT',
    };
}

    public function taxaIvaVigente(): float
    {
        if (($this->regime_fiscal ?? 'geral') === 'simplificado') {
            return 0.0;
        }

        return (float) ($this->iva_padrao ?? 14.0);
    }

    public function getTaxaIvaVigenteAttribute(): float
    {
        return $this->taxaIvaVigente();
    }

    // 🔗 Scope: Apenas ativas
    public function scopeAtivas($query)
    {
        return $query->where('status', 'ativo');
    }

    // 🔗 Scope: Por regime fiscal
    public function scopeRegime($query, string $regime)
    {
        return $query->where('regime_fiscal', $regime);
    }

    /**
     * Configura e retorna conexão do banco desta empresa
     */
    public function conectar(): void
    {
        config(['database.connections.tenant.database' => $this->db_name]);
        DB::purge('tenant');
        DB::reconnect('tenant');
    }

    /**
     * Verifica se banco existe
     */
    public function bancoExiste(): bool
    {
        if (empty($this->db_name)) {
            return false;
        }

        $result = DB::connection('landlord')->selectOne(
            'CALL faturaja_landlord.sp_tenant_database_exists(?)',
            [$this->db_name]
        );

        return (bool) ($result->database_exists ?? false);
    }

        public function subscricao(): HasOne
    {
        return $this->hasOne(Subscricao::class)->where('status', 'ativa')->latest();
    }

    // Ou histórico de assinaturas
    public function subscricoes(): HasMany
    {
        return $this->hasMany(Subscricao::class);
    }
    public function subscricaoAtiva()
{
    return $this->hasOne(Subscricao::class)->where('status', 'ativa')->with('plano');
}

}
