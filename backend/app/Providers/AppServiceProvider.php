<?php

namespace App\Providers;

use Illuminate\Support\ServiceProvider;
use Illuminate\Support\Facades\DB;
use App\Observers\EmpresaObserver;
use Illuminate\Support\Facades\Config;
use App\Models\Empresa;
use Illuminate\Http\Request;
use Illuminate\Cache\RateLimiting\Limit;
use Illuminate\Support\Facades\RateLimiter;

class AppServiceProvider extends ServiceProvider
{
    public function register(): void
    {
        $this->app->bind('current.empresa', function ($app) {
            $tenantId = session('tenant_id');

            if ($tenantId) {
                return Empresa::on('landlord')->find($tenantId);
            }

            return null;
        });
    }

    public function boot(): void
    {
        RateLimiter::for('login', fn(Request $r) => [
            Limit::perMinute(5)->by(
                strtolower((string) $r->input('email')) . '|' . $r->ip()
            ),
            Limit::perMinute(30)->by($r->ip()),
        ]);

        Empresa::observe(EmpresaObserver::class);

        // Rotas públicas independentes da sessão do tenant.
        if ($this->isPublicLandlordRequest()) {
            return;
        }

        // Configuração automática da ligação tenant.
        if (session()->has('tenant_id')) {
            $tenantId = session('tenant_id');
            $empresa = Empresa::on('landlord')->find($tenantId);

            if ($empresa && $empresa->status === 'ativo') {
                Config::set(
                    'database.connections.tenant.database',
                    $empresa->db_name
                );

                DB::purge('tenant');
                DB::reconnect('tenant');
                Config::set('database.default', 'tenant');
            }
        }
    }

    private function isPublicLandlordRequest(): bool
    {
        if (!app()->bound('request')) {
            return false;
        }

        $request = request();
        $path = $request->path();

        return str_starts_with($path, 'api/landlord/')
            || str_starts_with($path, 'api/print-agent/')
            || in_array($path, [
                'login',
                'register',
                'sanctum/csrf-cookie',
                'auth/callback',
                'onboarding',
                'freelancer/onboarding',
            ], true);
    }
}
