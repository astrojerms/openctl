<script lang="ts">
  import { onDestroy } from 'svelte';
  import { stringify } from 'yaml';
  import { blueprints, type NamedDeployment } from '../lib/blueprints';
  import { auth, canMutate } from '../lib/auth';
  import { UnauthorizedError } from '../lib/api';
  import { routeHref } from '../lib/router';
  import DeploymentStep from '../components/DeploymentStep.svelte';
  export let name: string;
  let seen = '';
  let record: NamedDeployment | null = null;
  let error = '';
  let loading = false;
  let active = true;
  let request = new AbortController();
  function fail(cause: unknown) {
    if (cause instanceof UnauthorizedError) auth.set({ kind: 'signed-out' });
    error = cause instanceof Error ? cause.message : 'Deployment metadata unavailable.';
  }
  async function load() {
    request.abort(); const current = request = new AbortController();
    record = null; error = ''; loading = true;
    try {
      const result = await blueprints.deployment(name, { signal: current.signal });
      if (active && current === request) record = result;
    } catch (cause) { if (active && current === request) fail(cause); }
    finally { if (active && current === request) loading = false; }
  }
  async function remove() {
    if (!record || !editable || loading || !confirm(`Forget deployment ${record.name}? This removes tracking only. Every underlying resource is preserved. Active, unknown or pruned requests block deletion.`)) return;
    loading = true; error = ''; const current = request;
    try {
      await blueprints.deleteDeployment(record.name, { signal: current.signal });
      if (active && current === request) window.location.hash = routeHref({ name: 'deployments' });
    } catch (cause) { if (active && current === request) fail(cause); }
    finally { if (active && current === request) loading = false; }
  }
  $: editable = $auth.kind === 'signed-in' && $canMutate;
  $: if (seen !== name) { seen = name; void load(); }
  onDestroy(() => { active = false; request.abort(); });
</script>

<section>
  <p><a href={routeHref({ name: 'deployments' })}>← Named deployments</a></p>
  <h2>Deployment: {name}</h2>
  <p>Immutable saved intent and operation history. There is no group Apply, dependency execution or automatic replay. Preview and authorize exactly one resource at a time; create prerequisites before dependent applications.</p>
  <button on:click={load} disabled={loading}>Refresh saved operation status</button>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if loading}<p role="status">Reading saved deployment…</p>{/if}
  {#if record}
    <p>Blueprint: <a href={routeHref({ name: 'blueprint', blueprint: record.blueprintName })}>{record.blueprintName}</a> · frozen revision {record.blueprintRevision}. Later definition edits or deletion do not change this instance.</p>
    <details><summary>Saved parameters — references are not resolved here</summary><pre>{stringify(record.parameters ?? {})}</pre></details>
    {#each record.steps as step (step.id)}<DeploymentStep deployment={record.name} {step} />{/each}
    <button on:click={remove} disabled={loading || !editable}>Forget tracking only — preserve all resources</button>
  {/if}
</section>

<style>
  section { max-width: 75rem; } pre { overflow: auto; } button { margin: .5rem 0; }
  .error { color: var(--error, currentColor); }
</style>
