import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { mount, tick, unmount } from 'svelte';
import DeploymentStep from './DeploymentStep.svelte';
import { blueprints, type NamedDeploymentStep } from '../lib/blueprints';
import { ApiError, operations, ping, session, type Operation } from '../lib/api';
import { auth } from '../lib/auth';
import { recordAuthority, resetAuthority } from '../lib/authority';
import { ops } from '../lib/ops';

const step: NamedDeploymentStep = { id: 'guest', title: 'Create guest', intentRevision: 'frozen-intent', createOnly: true,
  resource: { apiVersion: 'test.openctl.io/v1', kind: 'Machine', metadata: { name: 'one' }, spec: { size: 1 } },
  attempts: [{ requestId: 'original-key', actor: 'operator', recoveryStatus: 'unknown', allowDestructive: false, iKnowThisBreaksTheCluster: false }] };
const operation: Operation = { id: 'accepted-operation', requestId: 'original-key', type: 'apply', status: 'running', apiVersion: step.resource.apiVersion, kind: step.resource.kind, resourceName: 'one' };
let host: HTMLDivElement;
let component: Record<string, unknown> | undefined;
let accepted = false;
beforeEach(() => {
  host = document.createElement('div'); document.body.append(host); sessionStorage.clear(); accepted = false; ops.set([]);
  auth.set({ kind: 'signed-in', me: { principalId: 'operator', userId: 'operator', sessionId: 'session', role: 'admin' } }); recordAuthority('mirror');
  vi.spyOn(ping, 'ping').mockResolvedValue({ echo: '', serverVersion: 'fixture', controllerId: 'controller', supportsIdempotentApply: true });
  vi.spyOn(session, 'whoami').mockResolvedValue({ principalId: 'operator', userId: 'operator', sessionId: 'session', role: 'admin' });
  vi.spyOn(blueprints, 'previewStep').mockResolvedValue({ resource: step.resource, intentRevision: step.intentRevision, createOnly: true, preview: { operation: 'create', summary: 'Create this machine' } });
  vi.spyOn(blueprints, 'applyStep').mockImplementation(async () => { accepted = true; return { requestId: 'original-key', operationId: operation.id }; });
  vi.spyOn(operations, 'byRequest').mockImplementation(async () => { if (!accepted) throw new ApiError(404, 'not admitted'); return operation; });
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('Unexpected network request')));
});
afterEach(async () => {
  if (component) await unmount(component); component = undefined; host.remove(); sessionStorage.clear(); ops.set([]);
  resetAuthority(); auth.set({ kind: 'unknown' }); vi.restoreAllMocks(); vi.unstubAllGlobals();
});
async function settle() { for (let i = 0; i < 12; i++) { await Promise.resolve(); await tick(); } }
async function open(value = step) { component = mount(DeploymentStep, { target: host, props: { deployment: 'instance', step: value } }); await settle(); }
function button(label: string) { const node = [...host.querySelectorAll<HTMLButtonElement>('button')].find((item) => item.textContent?.trim() === label); if (!node) throw new Error(`Missing ${label}`); return node; }
async function previewAndApprove() {
  button('Preview this resource').click(); await settle();
  const checkbox = [...host.querySelectorAll<HTMLLabelElement>('label')].find((item) => item.textContent?.includes('I reviewed this exact resource'))!.querySelector<HTMLInputElement>('input')!;
  checkbox.checked = true; checkbox.dispatchEvent(new Event('change', { bubbles: true })); await tick();
}

describe('named deployment resource recovery', () => {
  it('keeps unknown server history recovery-only until explicit same-key recovery and a fresh one-resource approval', async () => {
    await open();
    expect(operations.byRequest).not.toHaveBeenCalled(); expect(blueprints.applyStep).not.toHaveBeenCalled();
    await previewAndApprove();
    expect(button('Apply this resource only').disabled).toBe(true);
    button('Recover this request without resubmitting').click(); await settle();
    expect(blueprints.applyStep).not.toHaveBeenCalled();
    expect(host.textContent).toContain('original-key');
    await unmount(component!); component = undefined; host.replaceChildren();
    await open();
    expect(blueprints.previewStep).toHaveBeenCalledTimes(1); expect(blueprints.applyStep).not.toHaveBeenCalled();
    expect(host.querySelector('input[type="checkbox"]')).toBeNull();
    await previewAndApprove();
    expect(button('Retry exact saved request').disabled).toBe(false);
    button('Retry exact saved request').click(); await settle();
    expect(blueprints.applyStep).toHaveBeenCalledOnce();
    expect(blueprints.applyStep).toHaveBeenCalledWith('instance', 'guest', 'original-key', 'frozen-intent', false, false, expect.objectContaining({ signal: expect.any(AbortSignal) }));
    expect(host.textContent).toContain('accepted-operation'); expect(host.textContent).toContain('running');
  });

  it('never replaces another actor’s unknown association or turns pruned history into another Apply', async () => {
    await open({ ...step, attempts: [{ ...step.attempts![0], actor: 'another-operator', recoveryStatus: 'pruned', operationId: 'pruned-operation' }] });
    button('Recover this request without resubmitting').click(); await settle();
    expect(host.textContent).toContain('another principal');
    await previewAndApprove();
    expect(button('Apply this resource only').disabled).toBe(true);
    expect(blueprints.applyStep).not.toHaveBeenCalled(); expect(operations.byRequest).not.toHaveBeenCalled();
  });
});
