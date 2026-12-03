<?php

namespace App\Http\Middleware;

use App\Models\Empresa;
use App\Models\Printing\PrintAgent;
use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

class AuthenticatePrintAgent
{
    public function handle(Request $request, Closure $next): Response
    {
        $token = $request->bearerToken();

        if (!$token || !str_starts_with($token, 'fja_')) {
            return response()->json([
                'message' => 'Credencial do agente ausente ou inválida.',
            ], 401);
        }

        $hash = hash('sha256', $token);

        $agent = PrintAgent::where('credential_hash', $hash)
            ->where('status', 'active')
            ->whereNull('revoked_at')
            ->first();

        if (!$agent) {
            return response()->json([
                'message' => 'Agente não autorizado ou credencial revogada.',
            ], 401);
        }

        $empresa = Empresa::on('landlord')->find($agent->empresa_id);

        if (!$empresa || $empresa->status !== 'ativo') {
            return response()->json([
                'message' => 'Empresa inactiva ou inexistente.',
            ], 403);
        }

        // Identidade determinada exclusivamente pela credencial.
        $request->attributes->set('print_agent', $agent);
        $request->attributes->set('print_empresa', $empresa);

        return $next($request);
    }
}
