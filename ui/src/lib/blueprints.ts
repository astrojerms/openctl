import { api, type ApplyResponse, type DryRunApplyResponse, type Operation, type RequestOptions, type Resource } from './api';
import type { ComposeInputs } from './compose';

export interface BlueprintParameter {
  name: string;
  type: 'string' | 'int' | 'bool' | 'object';
  description?: string;
  required?: boolean;
  default?: unknown;
  enum?: unknown[];
}
export interface BlueprintDefinition {
  parameters: BlueprintParameter[];
  steps: { id: string; title: string; createOnly?: boolean; resource?: Resource; template?: string; params?: Record<string, unknown> }[];
}
export interface Blueprint {
  name: string;
  description?: string;
  revision: string;
  definition: BlueprintDefinition;
  createdAt?: string;
  updatedAt?: string;
}
export interface DeploymentAttempt {
  requestId: string;
  actor: string;
  allowDestructive?: boolean;
  iKnowThisBreaksTheCluster?: boolean;
  associatedAt?: string;
  recoveryStatus: string;
  operation?: Operation;
  operationId?: string;
}
export interface NamedDeploymentStep {
  id: string;
  title: string;
  createOnly: boolean;
  resource: Resource;
  intentRevision: string;
  attempts?: DeploymentAttempt[];
}
export interface NamedDeployment {
  name: string;
  blueprintName: string;
  blueprintRevision: string;
  parameters?: Record<string, unknown>;
  steps: NamedDeploymentStep[];
  createdAt?: string;
}
export interface RenderedBlueprint {
  blueprintRevision: string;
  parameters: Record<string, unknown>;
  steps: NamedDeploymentStep[];
}
export interface DeploymentStepPreview {
  resource: Resource;
  intentRevision: string;
  preview: DryRunApplyResponse;
  createOnly: boolean;
}
const stepURL = (name: string, id: string) => `/v1/deployments/${encodeURIComponent(name)}/steps/${encodeURIComponent(id)}`;
export const blueprints = {
  list: (opts?: RequestOptions) => api.get<{ blueprints?: Blueprint[] }>('/v1/blueprints', opts),
  get: (name: string, opts?: RequestOptions) => api.get<Blueprint>(`/v1/blueprints/${encodeURIComponent(name)}`, opts),
  create: (name: string, description: string, definition: BlueprintDefinition, opts?: RequestOptions) => api.post<Blueprint>('/v1/blueprints', { name, description, definition }, opts),
  update: (name: string, description: string, definition: BlueprintDefinition, expectedRevision: string, opts?: RequestOptions) => api.put<Blueprint>(`/v1/blueprints/${encodeURIComponent(name)}`, { description, definition, expectedRevision }, opts),
  delete: (name: string, revision: string, opts?: RequestOptions) => api.delete<{}>(`/v1/blueprints/${encodeURIComponent(name)}?expected_revision=${encodeURIComponent(revision)}`, opts),
  render: (name: string, parameters: Record<string, unknown>, expectedRevision: string, opts?: RequestOptions) => api.post<RenderedBlueprint>(`/v1/blueprints/${encodeURIComponent(name)}:render`, { parameters, expectedRevision }, opts),
  deployments: (opts?: RequestOptions) => api.get<{ deployments?: NamedDeployment[] }>('/v1/deployments', opts),
  deployment: (name: string, opts?: RequestOptions) => api.get<NamedDeployment>(`/v1/deployments/${encodeURIComponent(name)}`, opts),
  createDeployment: (name: string, blueprintName: string, expectedBlueprintRevision: string, parameters: Record<string, unknown>, opts?: RequestOptions) => api.post<NamedDeployment>('/v1/deployments', { name, blueprintName, expectedBlueprintRevision, parameters }, opts),
  deleteDeployment: (name: string, opts?: RequestOptions) => api.delete<{}>(`/v1/deployments/${encodeURIComponent(name)}?confirm_record_only=true`, opts),
  previewStep: (name: string, id: string, opts?: RequestOptions) => api.post<DeploymentStepPreview>(stepURL(name, id) + ':preview', {}, opts),
  applyStep: (name: string, id: string, requestId: string, expectedIntentRevision: string, allowDestructive: boolean, iKnowThisBreaksTheCluster: boolean, opts?: RequestOptions) => api.post<ApplyResponse>(stepURL(name, id) + ':apply', { requestId, expectedIntentRevision, allowDestructive, iKnowThisBreaksTheCluster }, opts),
};

const parameter = (name: string) => ({ $param: name });
export function blueprintFromCompose(input: ComposeInputs): BlueprintDefinition {
  const parameters: BlueprintParameter[] = [
    { name: 'applicationName', type: 'string', required: true, description: 'A distinct managed application name for this instance.' },
    { name: 'vmName', type: 'string', required: true, description: input.createVM ? 'A new dedicated VM name.' : 'An existing saved managed Docker guest.' },
    { name: 'sshUser', type: 'string', required: true, default: input.sshUser, description: 'Guest SSH user.' },
    { name: 'privateKeyFile', type: 'string', required: true, description: 'Controller-host private-key path, preferably a managed SSH access profile.' },
    { name: 'knownHostsFile', type: 'string', required: true, description: 'A separately verified per-guest known_hosts path. Never reuse another VM’s trust implicitly.' },
    { name: 'port', type: 'int', required: true, default: input.port, description: 'Guest loopback HTTP port; no public endpoint.' },
    { name: 'welcomeText', type: 'string', required: true, default: input.welcomeText, description: 'Non-sensitive welcome message.' },
  ];
  const steps: BlueprintDefinition['steps'] = [];
  if (input.createVM) {
    parameters.push(
      { name: 'context', type: 'string', required: true, ...(input.context ? { default: input.context } : {}), description: 'Active Proxmox context.' },
      { name: 'node', type: 'string', required: true, ...(input.node ? { default: input.node } : {}), description: 'Explicit Proxmox node.' },
      { name: 'templateVMID', type: 'int', required: true, ...(input.templateVMID > 0 ? { default: input.templateVMID } : {}), description: 'Clean Ubuntu 24.04 amd64 cloud-init template VMID.' },
      { name: 'cpuCores', type: 'int', required: true, default: input.cpuCores },
      { name: 'memoryMiB', type: 'int', required: true, default: input.memoryMiB },
      { name: 'diskGiB', type: 'int', required: true, default: input.diskGiB },
      { name: 'storage', type: 'string', required: true, default: input.storage },
      { name: 'bridge', type: 'string', required: true, default: input.bridge },
      { name: 'sshKey', type: 'string', required: true, description: 'Public key corresponding to this instance’s selected controller SSH identity.' },
    );
    steps.push({ id: 'guest', title: 'Provision Ubuntu Docker guest', createOnly: true, template: 'docker-host-vm', params: Object.fromEntries(['context', 'node', 'templateVMID', 'cpuCores', 'memoryMiB', 'diskGiB', 'storage', 'bridge', 'sshKey'].map((key) => [key, parameter(key)])) });
    steps[0].params!.name = parameter('vmName');
  }
  steps.push({ id: 'application', title: 'Deploy Docker welcome application', createOnly: true, template: 'compose-application', params: {
    name: parameter('applicationName'), vmName: parameter('vmName'), sshUser: parameter('sshUser'), privateKeyFile: parameter('privateKeyFile'),
    knownHostsFile: parameter('knownHostsFile'), port: parameter('port'), welcomeText: parameter('welcomeText'),
  } });
  return { parameters, steps };
}

export function parameterValues(definition: BlueprintDefinition): Record<string, unknown> {
  return Object.fromEntries((definition.parameters ?? []).flatMap((parameter) => parameter.default !== undefined
    ? [[parameter.name, structuredClone(parameter.default)]]
    : parameter.required && parameter.type === 'bool' ? [[parameter.name, false]] : []));
}
export function stepHistory(step: NamedDeploymentStep): { state: string; latest?: DeploymentAttempt } {
  const latest = step.attempts?.at(-1);
  return { state: latest?.operation?.status ?? latest?.recoveryStatus ?? 'not submitted', latest };
}
