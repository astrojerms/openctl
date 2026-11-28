<script lang="ts">
  import { onDestroy } from 'svelte';
  import { blueprints, stepHistory, type Blueprint, type NamedDeployment } from '../lib/blueprints';
  import { UnauthorizedError } from '../lib/api';
  import { auth, canMutate } from '../lib/auth';
  import { routeHref } from '../lib/router';
  export let mode: 'blueprints' | 'deployments' = 'blueprints';
  let seen = '';
  let definitions: Blueprint[] = [];
  let deployments: NamedDeployment[] = [];
  let error = '';
  let loading = false;
  let active = true;
  let request = new AbortController();
  async function load() {
    request.abort(); const current = request = new AbortController(); const selected = mode;
    definitions = []; deployments = []; error = ''; loading = true;
    try {
      if (selected === 'blueprints') { const result = await blueprints.list({ signal: current.signal }); if (active && current === request) definitions = result.blueprints ?? []; }
      else { const result = await blueprints.deployments({ signal: current.signal }); if (active && current === request) deployments = result.deployments ?? []; }
    } catch (cause) {
      if (!active || current !== request) return;
      if (cause instanceof UnauthorizedError) auth.set({ kind: 'signed-out' });
      error = cause instanceof Error ? cause.message : 'Saved intent is unavailable.';
    } finally { if (active && current === request) loading = false; }
  }
  $: if (seen !== mode) { seen = mode; void load(); }
  onDestroy(() => { active = false; request.abort(); });
</script>

<section>
  <h2>{mode === 'blueprints' ? 'Reusable blueprints' : 'Named deployments'}</h2>
  <nav><a href={routeHref({ name: 'blueprints' })}>Blueprints</a> · <a href={routeHref({ name: 'deployments' })}>Deployments</a></nav>
  <p>Saved intent and native operation history, not a global plan or live health scan. Infrastructure changes require a separate preview and Apply for each resource.</p>
  <button on:click={load} disabled={loading}>Refresh saved status</button>
  {#if $auth.kind === 'signed-in' && $canMutate}<a href={routeHref({ name: 'blueprint', blueprint: '' })}>Create blueprint</a>{/if}
  {#if loading}<p role="status">Reading saved {mode}…</p>{/if}
  {#if error}<p role="alert" class="error">{error}</p>{/if}
  {#if mode === 'blueprints'}
    {#if !loading && !error && !definitions.length}<p>No saved blueprints. Start with the Compose workflow or create a typed definition.</p>{/if}
    {#each definitions as definition}<article><h3><a href={routeHref({ name: 'blueprint', blueprint: definition.name })}>{definition.name}</a></h3><p>{definition.description ?? ''}</p><p>{definition.definition.steps.length} independent resource steps · revision {definition.revision}</p></article>{/each}
  {:else}
    {#if !loading && !error && !deployments.length}<p>No deployment snapshots. Render and name an instance from a saved blueprint.</p>{/if}
    {#each deployments as deployment}
      <article><h3><a href={routeHref({ name: 'deployment', deployment: deployment.name })}>{deployment.name}</a></h3><p>Snapshot of {deployment.blueprintName} · {deployment.blueprintRevision}</p>
        <ul>{#each deployment.steps as step}<li>{step.title || step.id}: {step.resource.kind}/{step.resource.metadata.name} — {stepHistory(step).state}</li>{/each}</ul>
      </article>
    {/each}
  {/if}
</section>

<style>
  section { max-width: 70rem; } article { margin: 1rem 0; padding: .8rem; border: 1px solid #7775; overflow-wrap: anywhere; }
  button { margin: .6rem 1rem .6rem 0; } .error { color: #f87171; } @media (prefers-color-scheme: light) { .error { color: #b91c1c; } }
</style>
