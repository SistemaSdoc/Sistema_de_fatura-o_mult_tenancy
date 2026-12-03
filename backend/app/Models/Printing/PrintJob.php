<?php

namespace App\Models\Printing;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Support\Str;

class PrintJob extends Model
{
    protected $connection = 'landlord';
    protected $table = 'print_jobs';

    public $incrementing = false;
    protected $keyType = 'string';

    public const QUEUED = 'queued';
    public const CLAIMED = 'claimed';
    public const PRINTING = 'printing';
    public const PRINTED = 'printed';
    public const FAILED = 'failed';
    public const UNKNOWN = 'unknown';

    protected $fillable = [
        'id', 'empresa_id', 'agent_id', 'printer_id',
        'document_type', 'document_id', 'payload_encrypted',
        'status', 'priority', 'attempts', 'max_attempts',
        'idempotency_key', 'lease_token', 'lease_expires_at',
        'queued_at', 'claimed_at', 'started_at', 'completed_at',
        'error_code', 'error_message', 'result_metadata',
    ];

    protected $hidden = ['payload_encrypted', 'lease_token'];

    protected $casts = [
        'priority' => 'integer',
        'attempts' => 'integer',
        'max_attempts' => 'integer',
        'lease_expires_at' => 'datetime',
        'queued_at' => 'datetime',
        'claimed_at' => 'datetime',
        'started_at' => 'datetime',
        'completed_at' => 'datetime',
        'result_metadata' => 'array',
    ];

    protected static function booted(): void
    {
        static::creating(function (self $job) {
            $job->id ??= (string) Str::uuid();
            $job->queued_at ??= now();
        });
    }

    public function agent(): BelongsTo
    {
        return $this->belongsTo(PrintAgent::class, 'agent_id');
    }

    public function logs(): HasMany
    {
        return $this->hasMany(PrintJobLog::class, 'job_id');
    }

    public function scopeForEmpresa($query, string $empresaId)
    {
        return $query->where('empresa_id', $empresaId);
    }

    public function isTerminal(): bool
    {
        return in_array($this->status, [
            self::PRINTED, self::FAILED, self::UNKNOWN,
        ], true);
    }
}
