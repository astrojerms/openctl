<script lang="ts">
  import { onDestroy } from 'svelte';
  import { get } from 'svelte/store';
  import { stringify } from 'yaml';
  import { operations, UnauthorizedError, type ApplyRequest, type Operation } from '../lib/api';
  import { auth } from '../lib/auth';
  import { canEditDesired, desiredMutationHint } from '../lib/authority';
  import { blueprints, stepHistory, type NamedDeploymentStep, type DeploymentAttempt, type DeploymentStepPreview } from '../lib/blueprints';
  import { applyAttemptKey, createApplyAttempt, type ApplyAttemptScope, type ApplyAttemptRecord } from '../lib/applyAttempt';
  import { loadReviewBinding, type ReviewBinding } from '../lib/deploymentReview';
  import { ops } from '../lib/ops';
  import { routeHref } from '../lib/router';
  import DeploymentPreview from './DeploymentPreview.svelte';
  import ApplyAttemptPanel from './ApplyAttemptPanel.svelte';
  import ManagedAccess from './ManagedAccess.svelte';
  import { APP_API, VM_API } from '../lib/deployment';

  export let deployment: string;
  export let step: NamedDeploymentStep;
  let preview: DeploymentStepPreview | null = null;
  let reviewing = false;
  let approved = false;
  let checkedGates: Record<string, boolean> = {};
  let error = '';
  let binding: ReviewBinding | null = null;
  let active = true;
  let request = new AbortController();
  let observedRow: Operation | null = null;
  let opened = '';
  const scope = (): ApplyAttemptScope => ({ source: 'deployment', deployment, step: step.id, intentRevision: step.intentRevision,
    apiVersion: step.resource.apiVersion, kind: step.resource.kind, name: step.resource.metadata.name });
  const attempt = createApplyAttempt({
    storage: () => sessionStorage,
    canSubmit: () => active && get(auth).kind === 'signed-in' && get(canEditDesired),
    onUnauthorized: () => auth.set({ kind: 'signed-out' }),
    api: {
      binding: async (options) => { const result = await loadReviewBinding(options); if (active) binding = result; return result; },
      byRequest: (id, children, options) => operations.byRequest(id, children, options),
      apply: (wire, options) => blueprints.applyStep(deployment, step.id, wire.requestId!, step.intentRevision, wire.allowDestructive === true, wire.iKnowThisBreaksTheCluster === true, options),
      requestId: () => crypto.randomUUID(),
    },
  });
  function invalidate() { request.abort(); request = new AbortController(); preview = null; approved = false; checkedGates = {}; reviewing = false; }
  function fail(cause: unknown) {
    if (cause instanceof UnauthorizedError) auth.set({ kind: 'signed-out' });
    error = cause instanceof Error ? cause.message : 'Resource review unavailable.';
  }
  async function review() {
    invalidate(); const current = request; error = ''; reviewing = true;
    try {
      const result = await blueprints.previewStep(deployment, step.id, { signal: current.signal });
      if (!active || current !== request) return;
      if (result.intentRevision !== step.intentRevision || !!result.createOnly !== !!step.createOnly
        || result.resource.apiVersion !== step.resource.apiVersion || result.resource.kind !== step.resource.kind
        || result.resource.metadata.name !== step.resource.metadata.name) throw new Error('Saved deployment intent changed. Reload the deployment before reviewing it.');
      preview = result; checkedGates = Object.fromEntries((result.preview.requiredGates ?? []).map((gate) => [gate, false]));
    } catch (cause) { if (active && current === request) fail(cause); }
    finally { if (active && current === request) reviewing = false; }
  }
  function ready() { return active && get(auth).kind === 'signed-in' && get(canEditDesired) && applyReady; }
  async function apply(retransmit = false) {
    if (!ready() || !preview) return;
    const reviewed = preview; const gates = { ...checkedGates }; const current = request;
    const wire: ApplyRequest = { resource: reviewed.resource, createOnly: !!step.createOnly,
      allowDestructive: gates.allow_destructive ?? false, iKnowThisBreaksTheCluster: gates.i_know_this_breaks_the_cluster ?? false };
    const stillReviewed = () => ready() && current === request && reviewed === preview
      && Object.entries(gates).every(([key, value]) => value === checkedGates[key]);
    if (retransmit) await attempt.retransmit(wire, stillReviewed);
    else await attempt.submit(wire, stillReviewed);
    if (active && current === request) {
      const acknowledged = !!get(attempt).attempt?.operationId && !get(attempt).error;
      invalidate();
      if (acknowledged) await attempt.recover();
    }
  }
  async function recoverSaved(saved: DeploymentAttempt) {
    error = ''; invalidate();
    try {
      await attempt.verify();
      const state = get(attempt);
      if (!active || !state.ready || !binding || state.busy) return;
      if (state.attempt) {
        if (state.attempt.requestId !== saved.requestId) throw new Error('This tab already holds another request. Recover it first; its identity will not be overwritten.');
      } else {
        if (saved.actor !== binding.userId) throw new Error('This saved request belongs to another principal. Its history is read-only in this session.');
        const record: ApplyAttemptRecord = { version: 1, binding: { ...binding }, scope: scope(),
          target: { apiVersion: step.resource.apiVersion, kind: step.resource.kind, name: step.resource.metadata.name },
          requestId: saved.requestId, ...(saved.operationId ? { operationId: saved.operationId } : {}),
          flags: { createOnly: !!step.createOnly, allowDestructive: !!saved.allowDestructive, iKnowThisBreaksTheCluster: !!saved.iKnowThisBreaksTheCluster } };
        sessionStorage.setItem(applyAttemptKey(scope()), JSON.stringify(record));
        await attempt.verify();
      }
      if (active) await attempt.recover();
    } catch (cause) { if (active) fail(cause); }
  }
  async function reviewNew() {
    invalidate();
    if (get(attempt).operation?.status !== 'succeeded' && await attempt.reviewNew() && active) await review();
  }
  function observe(rows: Operation[], id: string) {
    const row = rows.find((candidate) => candidate.id === id);
    if (!row || row === observedRow) return;
    observedRow = row; attempt.observe(row);
  }
  $: applyReady = !!session && $canEditDesired && !succeeded && approved && !reviewing && !!preview
    && !preview.preview.validationErrors?.length && !preview.preview.fieldErrors?.length
    && !preview.resource.metadata.ownerRefs?.length && !!preview.preview.operation
    && (!step.createOnly || preview.preview.operation === 'create')
    && (preview.preview.requiredGates ?? []).every((gate) => ['allow_destructive', 'i_know_this_breaks_the_cluster'].includes(gate) && checkedGates[gate]);
  $: session = $auth.kind === 'signed-in' ? $auth.me : null;
  $: if (JSON.stringify([scope(), session]) !== opened) {
    opened = JSON.stringify([scope(), session]); invalidate(); binding = null; void attempt.open(scope(), session);
  }
  $: if (!$canEditDesired || !session) invalidate();
  $: observe($ops, $attempt.attempt?.operationId ?? '');
  $: history = stepHistory(step);
  $: succeeded = history.state === 'succeeded' || $attempt.operation?.status === 'succeeded';
  $: outstanding = !!history.latest && (!history.latest.operation || !['succeeded', 'failed', 'interrupted', 'canceled'].includes(history.latest.operation.status));
  $: retryable = !!$attempt.attempt && !$attempt.operation && !$attempt.attempt.operationId;
  $: newBlocked = succeeded || outstanding || (!!$attempt.attempt && !$attempt.reviewingNew);
  $: retryFlagsMatch = !!$attempt.attempt?.flags && !!$attempt.attempt.flags.createOnly === !!step.createOnly
    && !!$attempt.attempt.flags.allowDestructive === !!checkedGates.allow_destructive
    && !!$attempt.attempt.flags.iKnowThisBreaksTheCluster === !!checkedGates.i_know_this_breaks_the_cluster;
  $: sshTarget = step.resource.apiVersion === APP_API ? step.resource.spec?.target as { privateKeyFile?: string; knownHostsFile?: string; host?: { $ref?: { apiVersion?: string; kind?: string; name?: string } } } | undefined : undefined;
  onDestroy(() => { active = false; request.abort(); attempt.close(); });
</script>

<article>
  <h3>{step.title || step.id}</h3>
  <p><a href={routeHref({ name: 'detail', apiVersion: step.resource.apiVersion, kind: step.resource.kind, resourceName: step.resource.metadata.name })}>{step.resource.kind}/{step.resource.metadata.name}</a> · {step.createOnly ? 'create only' : 'reconcile'} · saved operation status: <strong>{history.state}</strong></p>
  <p>Operation history is not live health. Open the resource for current observation and independent reconciliation.</p>
  <details><summary>Immutable desired resource</summary><pre>{stringify(step.resource)}</pre></details>
  {#if sshTarget?.host?.$ref?.apiVersion === VM_API && sshTarget.host.$ref.kind === 'VirtualMachine' && sshTarget.host.$ref.name && typeof sshTarget.privateKeyFile === 'string' && typeof sshTarget.knownHostsFile === 'string'}
    <ManagedAccess mode="verify" vmName={sshTarget.host.$ref.name} privateKeyFile={sshTarget.privateKeyFile} knownHostsFile={sshTarget.knownHostsFile} onprepared={invalidate} />
  {/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if step.attempts?.length}
    <details open><summary>Saved request history</summary>
      <ul>{#each step.attempts as saved}<li><code>{saved.requestId}</code> · {saved.actor} · {saved.operation?.status ?? saved.recoveryStatus}
        {#if saved.operationId}<code> · {saved.operationId}</code>{/if}
        <button type="button" on:click={() => recoverSaved(saved)} disabled={!!$attempt.busy || !$attempt.ready}>Recover this request without resubmitting</button>
      </li>{/each}</ul>
    </details>
  {/if}
  <ApplyAttemptPanel state={$attempt} onRecover={() => attempt.recover()} onVerify={() => attempt.verify()} onReviewNew={reviewNew} canReviewNew={!succeeded} />
  {#if succeeded}<p>This step succeeded. Use the <a href={routeHref({ name: 'edit', apiVersion: step.resource.apiVersion, kind: step.resource.kind, resourceName: step.resource.metadata.name, reconcile: true })}>independent resource editor</a> for later changes, not a deployment replay.</p>{/if}
  <button type="button" on:click={review} disabled={reviewing || !!$attempt.busy}>{reviewing ? 'Reading native preview…' : 'Preview this resource'}</button>
  {#if !$canEditDesired}<p>{$desiredMutationHint}</p>{/if}
  {#if outstanding}<p>An associated request is active, unknown or pruned. Recover that exact identity; no new request is available.</p>{/if}
  {#if preview}
    <DeploymentPreview preview={preview.preview} reviewed={!preview.preview.validationErrors?.length && !preview.preview.fieldErrors?.length}>
      <label class="check"><input type="checkbox" bind:checked={approved} disabled={!$canEditDesired || succeeded || !!$attempt.busy} /> I reviewed this exact resource, target and effects and authorize this one Apply.</label>
      {#each preview.preview.requiredGates ?? [] as gate}
        <label class="check"><input type="checkbox" bind:checked={checkedGates[gate]} disabled={!$canEditDesired || !!$attempt.busy || !['allow_destructive', 'i_know_this_breaks_the_cluster'].includes(gate)} /> {gate === 'allow_destructive' ? 'I authorize the reviewed destructive effects.' : gate === 'i_know_this_breaks_the_cluster' ? 'I understand this may break the cluster.' : `Unsupported gate: ${gate}`}</label>
      {/each}
      {#if retryable && !succeeded}
        <p>Retry only the same saved key, immutable snapshot and original flags. The controller first checks native history; a pruned or already accepted request is never replayed automatically.</p>
        <p>Original flags: allowDestructive={$attempt.attempt?.flags?.allowDestructive ? 'true' : 'false'}, iKnowThisBreaksTheCluster={$attempt.attempt?.flags?.iKnowThisBreaksTheCluster ? 'true' : 'false'}. Check any original true flags again below, even if the current preview no longer requests them.</p>
        {#each ['allow_destructive', 'i_know_this_breaks_the_cluster'] as gate}
          {#if !preview.preview.requiredGates?.includes(gate)}<label class="check"><input type="checkbox" bind:checked={checkedGates[gate]} disabled={!$canEditDesired || !!$attempt.busy} /> Fresh authorization for original {gate} flag</label>{/if}
        {/each}
        <button type="button" on:click={() => apply(true)} disabled={!applyReady || !retryFlagsMatch || !$attempt.ready || !!$attempt.busy}>Retry exact saved request</button>
      {:else}
        <button type="button" on:click={() => apply()} disabled={!applyReady || !$attempt.ready || !!$attempt.busy || newBlocked}>Apply this resource only</button>
      {/if}
    </DeploymentPreview>
  {/if}
</article>

<style>
  article { margin: 1.2rem 0; padding: 1rem; border: 1px solid var(--border, currentColor); overflow-wrap: anywhere; }
  button { margin: .5rem; } pre { overflow: auto; max-height: 25rem; } .check { display: flex; gap: .4rem; margin: .7rem 0; }
  .error { color: var(--error, currentColor); } code { user-select: all; }
</style>
