<?php

namespace App\Models\Printing;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Support\Str;

class PrintPairingCode extends Model
{
    protected $connection = 'landlord';
    protected $table = 'print_pairing_codes';

    public $incrementing = false;
    protected $keyType = 'string';

    protected $fillable = [
        'id', 'empresa_id', 'created_by_user_id',
        'code_hash', 'expires_at', 'consumed_at', 'agent_id',
    ];

    protected $hidden = ['code_hash'];

    protected $casts = [
        'expires_at' => 'datetime',
        'consumed_at' => 'datetime',
    ];

    protected static function booted(): void
    {
        static::creating(function (self $code) {
            $code->id ??= (string) Str::uuid();
        });
    }

    public function agent(): BelongsTo
    {
        return $this->belongsTo(PrintAgent::class, 'agent_id');
    }

    public function scopeForEmpresa($query, string $empresaId)
    {
        return $query->where('empresa_id', $empresaId);
    }

    public function isUsable(): bool
    {
        return $this->consumed_at === null && $this->expires_at?->isFuture();
    }
}
