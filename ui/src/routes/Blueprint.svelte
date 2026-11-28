<script lang="ts">
  import { onDestroy, setContext } from 'svelte';
  import { writable } from 'svelte/store';
  import { parse, stringify } from 'yaml';
  import { auth, canMutate } from '../lib/auth';
  import { UnauthorizedError } from '../lib/api';
  import { blueprints, blueprintFromCompose, parameterValues, type Blueprint, type BlueprintDefinition, type BlueprintParameter, type RenderedBlueprint } from '../lib/blueprints';
  import { composeDefaults } from '../lib/compose';
  import { routeHref } from '../lib/router';
  import MonacoEditor from '../components/MonacoEditor.svelte';
  import FormField from '../components/FormField.svelte';
  import ManagedAccess from '../components/ManagedAccess.svelte';
  import type { SSHAccess } from '../lib/provisioning';
  import type { FormField as Field } from '../lib/formSchema';

  export let name = '';
  let seen: string | undefined;
  let record: Blueprint | null = null;
  let draftName = '';
  let description = '';
  let definitionText = '';
  let values: Record<string, unknown> = {};
  let instanceName = '';
  let rendered: RenderedBlueprint | null = null;
  let renderedParameters = '';
  let managedAccess: SSHAccess | null = null;
  let dirty = false;
  let busy = false;
  let error = '';
  let active = true;
  let request = new AbortController();
  const formErrors = writable<Record<string, string>>({});
  setContext('resourceFormErrorsStore', formErrors);
  function fail(cause: unknown) {
    if (cause instanceof UnauthorizedError) auth.set({ kind: 'signed-out' });
    error = cause instanceof Error ? cause.message : 'Blueprint request failed.';
  }
  function invalidate() { rendered = null; renderedParameters = ''; }
  async function load(selected: string) {
    request.abort(); request = new AbortController(); const current = request;
    record = null; error = ''; busy = !!selected; dirty = false; invalidate(); values = {};
    if (!selected) {
      draftName = ''; description = ''; definitionText = stringify(blueprintFromCompose({ ...composeDefaults(), createVM: false }));
      return;
    }
    try {
      const result = await blueprints.get(selected, { signal: current.signal });
      if (!active || current !== request) return;
      record = result; draftName = result.name; description = result.description ?? ''; definitionText = stringify(result.definition);
      values = parameterValues(result.definition);
    } catch (cause) { if (active && current === request) fail(cause); }
    finally { if (active && current === request) busy = false; }
  }
  function editDefinition(text: string) { definitionText = text; dirty = true; invalidate(); }
  function field(parameter: BlueprintParameter): Field {
    return { name: parameter.name, type: parameter.type, optional: !parameter.required, description: parameter.description,
      enum: parameter.type === 'string' ? parameter.enum?.filter((value): value is string => typeof value === 'string') : undefined };
  }
  function setValue(key: string, value: unknown) {
    const next = { ...values, [key]: value };
    if (key === 'vmName' && managedAccess && managedAccess.vmName !== value) {
      delete next.privateKeyFile; delete next.knownHostsFile; delete next.sshKey; managedAccess = null;
    }
    values = next; invalidate();
  }
  function fillAccess(access: SSHAccess) {
    if (!record || access.vmName !== values.vmName) return;
    const available = new Set(record.definition.parameters.map((parameter) => parameter.name));
    values = { ...values, ...Object.fromEntries(Object.entries({ privateKeyFile: access.privateKeyFile, knownHostsFile: access.knownHostsFile, sshKey: access.publicKey }).filter(([key]) => available.has(key))) };
    managedAccess = access; invalidate();
  }
  async function save() {
    if (!editable || busy) return;
    invalidate(); error = ''; busy = true; const current = request;
    try {
      const definition = parse(definitionText) as BlueprintDefinition;
      const result = record
        ? await blueprints.update(record.name, description, definition, record.revision, { signal: current.signal })
        : await blueprints.create(draftName, description, definition, { signal: current.signal });
      if (!active || current !== request) return;
      record = result; dirty = false; values = parameterValues(result.definition); definitionText = stringify(result.definition);
      if (!name) window.location.hash = routeHref({ name: 'blueprint', blueprint: result.name });
    } catch (cause) { if (active && current === request) fail(cause); }
    finally { if (active && current === request) busy = false; }
  }
  async function render() {
    if (!record || dirty || busy || Object.keys($formErrors).length) return;
    error = ''; invalidate(); busy = true; const current = request;
    const expectedRecord = record; const parameters = structuredClone(values); const signature = JSON.stringify(parameters);
    try {
      const result = await blueprints.render(record.name, parameters, record.revision, { signal: current.signal });
      if (!active || current !== request || record !== expectedRecord || signature !== JSON.stringify(values) || dirty) return;
      if (result.blueprintRevision !== record.revision) throw new Error('Blueprint revision changed. Reload and render again.');
      rendered = result; renderedParameters = signature;
    } catch (cause) { if (active && current === request) fail(cause); }
    finally { if (active && current === request) busy = false; }
  }
  async function createInstance() {
    if (!editable || !record || !rendered || dirty || busy || Object.keys($formErrors).length || renderedParameters !== JSON.stringify(values)) return;
    busy = true; error = ''; const current = request;
    try {
      const result = await blueprints.createDeployment(instanceName, record.name, record.revision, structuredClone(values), { signal: current.signal });
      if (active && current === request) window.location.hash = routeHref({ name: 'deployment', deployment: result.name });
    } catch (cause) { if (active && current === request) fail(cause); }
    finally { if (active && current === request) busy = false; }
  }
  async function remove() {
    if (!record || !editable || busy || !confirm(`Delete blueprint ${record.name}? Existing deployment snapshots and infrastructure are not deleted.`)) return;
    busy = true; error = ''; const current = request;
    try {
      await blueprints.delete(record.name, record.revision, { signal: current.signal });
      if (active && current === request) window.location.hash = routeHref({ name: 'blueprints' });
    } catch (cause) { if (active && current === request) fail(cause); }
    finally { if (active && current === request) busy = false; }
  }
  $: editable = $auth.kind === 'signed-in' && $canMutate;
  $: if (seen !== name) { seen = name; void load(name); }
  $: if (!editable) invalidate();
  $: if (Object.keys($formErrors).length) invalidate();
  $: composeAccess = !!record?.definition.steps.some((step) => step.template === 'compose-application')
    && ['vmName', 'privateKeyFile', 'knownHostsFile'].every((name) => (record?.definition.parameters ?? []).some((parameter) => parameter.name === name && parameter.type === 'string'));
  onDestroy(() => { active = false; request.abort(); });
</script>

<section>
  <p><a href={routeHref({ name: 'blueprints' })}>← Blueprints</a></p>
  <h2>{name ? `Blueprint: ${name}` : 'Create a reusable blueprint'}</h2>
  <p>Named, parameterized intent. Saving or rendering does not provision anything. Instances preserve their own immutable resource snapshots; each resource is previewed and applied separately.</p>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if busy}<p role="status">Working…</p>{/if}
  {#if !name || record}
    <form on:submit|preventDefault={save}>
      <label>Name <input bind:value={draftName} required pattern={'[a-zA-Z0-9]([a-zA-Z0-9_.]|-){0,127}'} disabled={!!record || busy || !editable} /></label>
      <label>Description <input value={description} on:input={(event) => { description = event.currentTarget.value; dirty = true; invalidate(); }} disabled={busy || !editable} /></label>
      <h3>Definition</h3>
      <p>Exact <code>{'{"$param":"name"}'}</code> objects substitute typed parameters. Literal <code>$ref</code> and <code>$secret</code> markers remain controller-resolved. No expression language or global plan.</p>
      <div class="editor"><MonacoEditor value={definitionText} language="yaml" disabled={busy || !editable} on:change={(event) => editDefinition(event.detail)} /></div>
      <button disabled={busy || !editable || (!!record && !dirty)}>{record ? 'Save new revision' : 'Save blueprint'}</button>
      {#if record}<button type="button" on:click={remove} disabled={busy || !editable}>Delete definition only</button>{/if}
    </form>
    {#if record}
      <p class="hint">Revision {record.revision}. Reload before overwriting a conflict; existing deployment snapshots never change with this definition.</p>
      <h3>Create a named deployment</h3>
      <form on:submit|preventDefault={render}>
        <fieldset disabled={busy || dirty || !editable}>
          {#if composeAccess}
            <h4>Compose starter SSH helper</h4>
            <p>Enter the instance's VM name below, then explicitly prepare access. This fills only the starter's identity/trust parameters, not authorization or readiness.</p>
            <ManagedAccess vmName={typeof values.vmName === 'string' ? values.vmName : ''} privateKeyFile={typeof values.privateKeyFile === 'string' ? values.privateKeyFile : ''} knownHostsFile={typeof values.knownHostsFile === 'string' ? values.knownHostsFile : ''} onprepared={fillAccess} />
          {/if}
          {#each record.definition.parameters ?? [] as parameter (parameter.name)}
            <svelte:element this={parameter.type === 'bool' ? 'div' : 'label'} class="parameter"><strong>{parameter.name}</strong><FormField field={field(parameter)} value={values[parameter.name]} path={parameter.name} on:change={(event) => setValue(parameter.name, event.detail)} /></svelte:element>
          {/each}
          <button disabled={Object.keys($formErrors).length > 0}>Render resource snapshots</button>
        </fieldset>
      </form>
      {#if dirty}<p>Save the edited definition before rendering an instance.</p>{/if}
      {#if rendered}
        <h3>Rendered intent — not a provider preview</h3>
        {#each rendered.steps as step}<details open><summary>{step.title || step.id} · {step.resource.kind}/{step.resource.metadata.name} · {step.createOnly ? 'create only' : 'reconcile'}</summary><pre>{stringify(step.resource)}</pre></details>{/each}
        <form on:submit|preventDefault={createInstance}>
          <label>Deployment name <input bind:value={instanceName} required pattern={'[a-zA-Z0-9]([a-zA-Z0-9_.]|-){0,127}'} disabled={busy || !editable} /></label>
          <button disabled={busy || !editable || dirty || Object.keys($formErrors).length > 0 || renderedParameters !== JSON.stringify(values)}>Save deployment snapshot — no infrastructure changes</button>
        </form>
      {/if}
    {/if}
  {/if}
</section>

<style>
  section { max-width: 70rem; } label { display: flex; flex-direction: column; gap: .3rem; margin: .7rem 0; }
  input { padding: .45rem; } button { margin: .6rem .6rem .6rem 0; } .editor { height: 28rem; border: 1px solid #7775; }
  fieldset { border: 0; padding: 0; } .parameter { display: block; margin: .7rem 0; padding: .6rem; border: 1px solid #7775; }
  pre { overflow: auto; max-height: 30rem; } .hint { color: #888; overflow-wrap: anywhere; } .error { color: #f87171; }
  @media (prefers-color-scheme: light) { .error { color: #b91c1c; } }
</style>
