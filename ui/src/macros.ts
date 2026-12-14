// The service layer: this module's own routes, reached through the client the
// host handed over.
//
// `bind` comes from `macros-client`, which `make client` generates from
// openapi.json. It attaches one method per operation onto the transport of the
// host's client, so a call carries the person's session and goes to
// /api/v1/modules/<this module's namespace>/macros. Nothing here names a URL, a
// header or a token: a module's browser half never holds a credential.
import type { ModuleHost } from '@prusa/connect-ui/slots';
import { bind, type Operations } from 'macros-client';
import type { operations } from 'macros-client';

/** What GET /macros answers, as openapi.json declares it. */
export type ListMacrosResponse =
  operations['read-macros']['responses'][200]['content']['application/json'];

/** What POST /macros answers, as openapi.json declares it. */
export type CreateMacroResponse =
  operations['create-macro']['responses'][201]['content']['application/json'];

/** What POST /macros/{id}/send answers. */
export type SendMacroResponse =
  operations['send-macro']['responses'][200]['content']['application/json'];

/** Macro type from the response. */
export type Macro = CreateMacroResponse;

/** Request body for creating a macro. */
export interface MacroRequest {
  label: string;
  gcode: string;
  printer: string;
}

/** The routes, bound onto the host's client. */
export const macrosOn = (host: ModuleHost): Operations => {
  return bind(host.client);
};
