import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { createSampleRegistry } from './sample.js';
import { appendLifecycleEvent } from './protocol.js';
import { renderDashboard } from './render.js';
import { summarizeRegistry } from './protocol.js';
import { parseRegistry } from './validate.js';

const usage = (): string => [
  'Usage:',
  '  tracker init <output.json>',
  '  tracker validate <registry.json>',
  '  tracker summarize <registry.json>',
  '  tracker render <registry.json> <output.html>',
  '  tracker append <registry.json> <event.json>',
  '  tracker template <event-output.json>',
  '  tracker publish <registry.json> <output-dir>',
].join('\n');

const writeSample = ({ path }: { readonly path: string }): number => {
  writeFileSync(path, `${JSON.stringify(createSampleRegistry(), null, 2)}\n`, 'utf8');
  console.log(`Wrote sample registry to ${path}`);
  return 0;
};

const loadRegistry = ({ path }: { readonly path: string }) =>
  parseRegistry({ text: readFileSync(path, 'utf8') });

const validateFile = ({ path }: { readonly path: string }): number => {
  const result = loadRegistry({ path });
  if (!result.ok) {
    console.error(result.error.message);
    result.error.details.forEach((detail) => console.error(`- ${detail}`));
    return 1;
  }
  console.log('Registry validation passed.');
  return 0;
};

const summarizeFile = ({ path }: { readonly path: string }): number => {
  const result = loadRegistry({ path });
  if (!result.ok) {
    console.error(result.error.message);
    result.error.details.forEach((detail) => console.error(`- ${detail}`));
    return 1;
  }
  const summary = summarizeRegistry({ registry: result.value, now: new Date().toISOString() });
  console.log(JSON.stringify(summary, null, 2));
  return 0;
};

const renderFile = ({ registryPath, outputPath }: { readonly registryPath: string; readonly outputPath: string }): number => {
  const result = loadRegistry({ path: registryPath });
  if (!result.ok) {
    console.error(result.error.message);
    return 1;
  }
  writeFileSync(outputPath, renderDashboard({ registry: result.value, now: new Date().toISOString() }), 'utf8');
  console.log(`Wrote dashboard to ${outputPath}`);
  return 0;
};

const appendFile = ({ registryPath, eventPath }: { readonly registryPath: string; readonly eventPath: string }): number => {
  const result = loadRegistry({ path: registryPath });
  if (!result.ok) {
    console.error(result.error.message);
    return 1;
  }
  const input = JSON.parse(readFileSync(eventPath, 'utf8'));
  const event = appendLifecycleEvent({ registry: result.value, input });
  if (!event.ok) {
    console.error(event.error.message);
    event.error.details.forEach((detail) => console.error(`- ${detail}`));
    return 1;
  }
  const updated = { ...result.value, events: [...result.value.events, event.value] };
  writeFileSync(registryPath, `${JSON.stringify(updated, null, 2)}\n`, 'utf8');
  console.log(`Appended event ${event.value.id}`);
  return 0;
};

const writeEventTemplate = ({ path }: { readonly path: string }): number => {
  const template = {
    id: 'evt-000',
    proposalId: 'proposal-id',
    status: 'acknowledged',
    occurredAt: new Date().toISOString(),
    actorId: 'actor-id',
    rationale: 'Public explanation of this lifecycle transition.',
    implementationDeadline: '',
    costEstimate: '',
    modificationSummary: '',
    evidenceRefs: [{ label: 'Evidence label', url: 'https://example.org/evidence' }],
  };
  writeFileSync(path, `${JSON.stringify(template, null, 2)}\n`, 'utf8');
  console.log(`Wrote event template to ${path}`);
  return 0;
};

const publishFile = ({ registryPath, outputDir }: { readonly registryPath: string; readonly outputDir: string }): number => {
  const result = loadRegistry({ path: registryPath });
  if (!result.ok) {
    console.error(result.error.message);
    return 1;
  }
  mkdirSync(outputDir, { recursive: true });
  writeFileSync(join(outputDir, 'registry.json'), `${JSON.stringify(result.value, null, 2)}\n`, 'utf8');
  writeFileSync(join(outputDir, 'index.html'), renderDashboard({ registry: result.value, now: new Date().toISOString() }), 'utf8');
  console.log(`Published static tracker to ${outputDir}`);
  return 0;
};

export const runCli = ({ argv }: { readonly argv: readonly string[] }): number => {
  const [command, path, target] = argv;
  if (!command || !path) {
    console.error(usage());
    return 1;
  }
  if (command === 'init') return writeSample({ path });
  if (command === 'validate') return validateFile({ path });
  if (command === 'summarize') return summarizeFile({ path });
  if (command === 'render' && target) return renderFile({ registryPath: path, outputPath: target });
  if (command === 'append' && target) return appendFile({ registryPath: path, eventPath: target });
  if (command === 'template') return writeEventTemplate({ path });
  if (command === 'publish' && target) return publishFile({ registryPath: path, outputDir: target });
  console.error(usage());
  return 1;
};

if (process.argv[1]?.endsWith('cli.js')) {
  process.exitCode = runCli({ argv: process.argv.slice(2) });
}
