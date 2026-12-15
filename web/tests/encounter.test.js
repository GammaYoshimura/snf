import { test } from 'node:test';
import { strict as assert } from 'node:assert';
import { encounter } from '../src/encounter.js';
test('dos semillas cubren victoria y derrota, con cinco turnos como máximo', () => {
  const samples = Array.from({length: 100}, (_, seed) => encounter('farol', seed));
  assert.ok(samples.some(x => x.won)); assert.ok(samples.some(x => !x.won));
  assert.ok(samples.every(x => x.events.length <= 5 && x.events.length > 0));
  assert.deepEqual(encounter('boya', 42), encounter('boya', 42));
});
