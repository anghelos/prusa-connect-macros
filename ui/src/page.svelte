<script lang="ts">
  import { describeFault, type FaultText } from '@prusa/connect-ui/i18n';
  import {
    Button,
    Card,
    CardContent,
    CardHeader,
    CardTitle,
    FaultAlert,
    Input,
    Label,
    PageHeader,
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
    Textarea,
  } from '@prusa/connect-ui/primitives';

  import { type Macro, macrosOn } from './macros';
  import { heldHost } from './host';

  const host = heldHost();
  const t = host.t;

  let macros = $state<Macro[]>([]);
  let selectedPrinter = $state<string>('');
  let buttonLabel = $state<string>('');
  let gcode = $state<string>('');
  let fault = $state<FaultText | undefined>();
  let loading = $state(true);
  let isSubmitting = $state(false);

  // Mock printer list (in a real app, this would come from the host)
  const printers = $state([
    { id: 'printer-1', name: 'Printer 1' },
    { id: 'printer-2', name: 'Printer 2' },
    { id: 'printer-3', name: 'Printer 3' },
  ]);

  // Load macros when page opens
  $effect(() => {
    loadMacros();
  });

  async function loadMacros() {
    loading = true;
    fault = undefined;
    try {
      const response = await macrosOn(host).list(host.signal);
      macros = response.macros || [];
    } catch (error: unknown) {
      if (!host.signal.aborted) fault = describeFault(error);
    } finally {
      loading = false;
    }
  }

  async function addMacro() {
    if (!selectedPrinter || !buttonLabel || !gcode) {
      fault = {
        code: 'validation_error',
        title: 'Missing fields',
        detail: 'Please fill in all fields',
      };
      return;
    }

    isSubmitting = true;
    fault = undefined;

    try {
      const newMacro = await macrosOn(host).create(
        {
          label: buttonLabel,
          gcode,
          printer: selectedPrinter,
        },
        host.signal
      );

      macros = [...macros, newMacro];
      buttonLabel = '';
      gcode = '';
      selectedPrinter = '';
    } catch (error: unknown) {
      if (!host.signal.aborted) fault = describeFault(error);
    } finally {
      isSubmitting = false;
    }
  }

  async function deleteMacro(id: string) {
    try {
      await macrosOn(host).delete(id, host.signal);
      macros = macros.filter((m) => m.id !== id);
    } catch (error: unknown) {
      if (!host.signal.aborted) fault = describeFault(error);
    }
  }

  async function sendMacro(macro: Macro) {
    try {
      await macrosOn(host).send(macro.id, host.signal);
      fault = undefined;
    } catch (error: unknown) {
      if (!host.signal.aborted) fault = describeFault(error);
    }
  }
</script>

<div class="flex flex-col gap-6">
  <PageHeader title={t('macros.page.title')} />

  {#if fault}
    <FaultAlert {fault} />
  {/if}

  <!-- Configuration Section -->
  <Card>
    <CardHeader>
      <CardTitle>{t('macros.page.title')}</CardTitle>
    </CardHeader>
    <CardContent class="flex flex-col gap-6">
      <p class="text-sm text-muted-foreground">{t('macros.page.description')}</p>

      <div class="flex flex-col gap-4">
        <div class="flex flex-col gap-2">
          <Label for="printer">{t('macros.page.select-printer')}</Label>
          <Select bind:value={selectedPrinter}>
            <SelectTrigger id="printer">
              <SelectValue placeholder={t('macros.page.select-printer')} />
            </SelectTrigger>
            <SelectContent>
              {#each printers as printer (printer.id)}
                <SelectItem value={printer.id}>{printer.name}</SelectItem>
              {/each}
            </SelectContent>
          </Select>
        </div>

        <div class="flex flex-col gap-2">
          <Label for="label">{t('macros.page.button-label')}</Label>
          <Input
            id="label"
            bind:value={buttonLabel}
            placeholder="e.g., Heat to 200°C"
            disabled={isSubmitting}
          />
        </div>

        <div class="flex flex-col gap-2">
          <Label for="gcode">{t('macros.page.gcode')}</Label>
          <Textarea
            id="gcode"
            bind:value={gcode}
            placeholder="e.g., M109 S200"
            class="font-mono"
            disabled={isSubmitting}
          />
        </div>

        <Button
          onclick={addMacro}
          disabled={isSubmitting || !selectedPrinter || !buttonLabel || !gcode}
        >
          {t('macros.page.add-macro')}
        </Button>
      </div>
    </CardContent>
  </Card>

  <!-- Macros List Section -->
  <Card>
    <CardHeader>
      <CardTitle>Configured Macros</CardTitle>
    </CardHeader>
    <CardContent>
      {#if loading}
        <p class="text-sm text-muted-foreground">Loading...</p>
      {:else if macros.length === 0}
        <p class="text-sm text-muted-foreground">{t('macros.page.no-macros')}</p>
      {:else}
        <div class="flex flex-col gap-4">
          {#each macros as macro (macro.id)}
            <div class="flex items-center justify-between gap-4 rounded-lg border p-4">
              <div class="flex-1">
                <p class="font-medium">{macro.label}</p>
                <p class="text-sm text-muted-foreground">
                  Printer: {macro.printer} | G-code: <code>{macro.gcode}</code>
                </p>
              </div>
              <div class="flex gap-2">
                <Button
                  size="sm"
                  onclick={() => sendMacro(macro)}
                  variant="default"
                >
                  Send
                </Button>
                <Button
                  size="sm"
                  onclick={() => deleteMacro(macro.id)}
                  variant="outline"
                  class="text-destructive hover:bg-destructive hover:text-destructive-foreground"
                >
                  {t('macros.page.delete')}
                </Button>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </CardContent>
  </Card>
</div>

<style>
  code {
    @apply rounded bg-muted px-1.5 py-0.5 font-mono text-sm;
  }
</style>
