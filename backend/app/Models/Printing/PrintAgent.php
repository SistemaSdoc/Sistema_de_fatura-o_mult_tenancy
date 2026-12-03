<?php

namespace App\Models\Printing;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Support\Str;

class PrintAgent extends Model
{
    protected $connection = 'landlord';
    protected $table = 'print_agents';

    public $incrementing = false;
    protected $keyType = 'string';

    protected $fillable = [
        'id', 'empresa_id', 'name', 'hostname',
        'platform', 'architecture', 'agent_version',
        'credential_hash', 'status', 'capabilities',
        'metadata', 'paired_at', 'last_seen_at', 'revoked_at',
    ];

    protected $hidden = ['credential_hash'];

    protected $casts = [
        'capabilities' => 'array',
        'metadata' => 'array',
        'paired_at' => 'datetime',
        'last_seen_at' => 'datetime',
        'revoked_at' => 'datetime',
    ];

    protected static function booted(): void
    {
        static::creating(function (self $agent) {
            $agent->id ??= (string) Str::uuid();
        });
    }

    public function jobs(): HasMany
    {
        return $this->hasMany(PrintJob::class, 'agent_id');
    }

    public function pairingCodes(): HasMany
    {
        return $this->hasMany(PrintPairingCode::class, 'agent_id');
    }

    public function scopeForEmpresa($query, string $empresaId)
    {
        return $query->where('empresa_id', $empresaId);
    }

    public function isActive(): bool
    {
        return $this->status === 'active' && $this->revoked_at === null;
    }
}
