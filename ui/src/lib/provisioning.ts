import { api, type RequestOptions } from './api';

export interface SnippetSSH { hosts?: Record<string, string>; user?: string; identityFile?: string; knownHostsFile?: string }
export interface ProxmoxContextConfig {
  name: string; endpoint: string; node?: string; tokenId?: string; hasSecret?: boolean;
  tokenSecretFile?: string; caFile?: string; insecureSkipVerify?: boolean; snippetSsh?: SnippetSSH; defaultContext?: boolean;
}
export interface ActiveProxmoxContext { name: string; endpoint: string; defaultContext?: boolean }
export interface SaveProxmoxContextRequest {
  name: string; endpoint: string; node?: string; tokenId: string; tokenSecret?: string; tokenSecretFile?: string;
  caFile?: string; caPem?: string; snippetSsh?: SnippetSSH; knownHosts?: string; setDefault?: boolean;
}
export interface SSHIdentity { name: string; publicKey: string; privateKeyFile: string }
export interface SSHAccess {
  id: string; vmName: string; identityName: string; publicKey: string; privateKeyFile: string; knownHostsFile: string;
  state: 'unverified' | 'publishing' | 'verified'; vmIdentity?: string; ip?: string; keyFingerprint?: string;
}
export interface SSHAccessReview { access: SSHAccess; vmIdentity: string; ip: string; keyFingerprint: string }
export interface Placement {
  context: string; node?: string;
  nodes?: { name: string; maxCpu?: string; maxMemory?: string; freeMemory?: string }[];
  templates?: { vmid: string; name: string; disks?: { device: string; volume: string; size?: string }[] }[];
  storages?: { name: string; type?: string; total?: string; available?: string }[];
  bridges?: { name: string; active?: boolean; address?: string }[];
  diagnostics?: { code: string; configured?: boolean; message: string; blocking?: boolean }[];
}
const root = '/v1/provisioning';
export const provisioning = {
  contexts: (opts?: RequestOptions) => api.get<{ contexts?: ProxmoxContextConfig[]; activeContexts?: ActiveProxmoxContext[]; restartRequired?: boolean; message?: string }>(`${root}/proxmox/contexts`, opts),
  saveContext: (request: SaveProxmoxContextRequest, opts?: RequestOptions) => api.post<{ context: ProxmoxContextConfig; restartRequired: boolean; message: string }>(`${root}/proxmox/contexts`, request, opts),
  placement: (context: string, node = '', opts?: RequestOptions) => api.get<Placement>(`${root}/proxmox/placement?context=${encodeURIComponent(context)}&node=${encodeURIComponent(node)}`, opts),
  identities: (opts?: RequestOptions) => api.get<{ identities?: SSHIdentity[] }>(`${root}/ssh/identities`, opts),
  createIdentity: (name: string, opts?: RequestOptions) => api.post<{ identity: SSHIdentity }>(`${root}/ssh/identities`, { name }, opts),
  access: (opts?: RequestOptions, vmName = '') => api.get<{ access?: SSHAccess[] }>(`${root}/ssh/access?vmName=${encodeURIComponent(vmName)}`, opts),
  createAccess: (identityName: string, vmName: string, opts?: RequestOptions) => api.post<{ access: SSHAccess }>(`${root}/ssh/access`, { identityName, vmName }, opts),
  reviewAccess: (id: string, opts?: RequestOptions) => api.post<SSHAccessReview>(`${root}/ssh/access/${encodeURIComponent(id)}:review`, {}, opts),
  verifyAccess: (id: string, expectedVmIdentity: string, expectedIp: string, expectedKeyFingerprint: string, opts?: RequestOptions) => api.post<{ access: SSHAccess }>(`${root}/ssh/access/${encodeURIComponent(id)}:verify`, { expectedVmIdentity, expectedIp, expectedKeyFingerprint }, opts),
};
