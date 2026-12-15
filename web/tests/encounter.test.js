import { test } from 'node:test';
import { strict as assert } from 'node:assert';
import { encounter } from '../src/encounter.js';
test('dos semillas cubren victoria y derrota, con cinco turnos como máximo', () => {
  const samples = Array.from({length: 100}, (_, seed) => encounter('farol', seed));
  assert.ok(samples.some(x => x.won)); assert.ok(samples.some(x => !x.won));
  assert.ok(samples.every(x => x.events.length <= 5 && x.events.length > 0));
  assert.deepEqual(encounter('boya', 42), encounter('boya', 42));
});

import { settleTrip } from '../src/reward.js';
test('la victoria y la derrota solo se abonan una vez', () => {
  for (const [won, amount] of [[true, 3], [false, 1]]) {
    const guest = { sellos: 0, movements: [] }; const trip = { won, settled: false };
    assert.equal(settleTrip(guest, trip), true); assert.equal(settleTrip(guest, trip), false);
    assert.equal(guest.sellos, amount); assert.deepEqual(guest.movements, [amount]);
  }
});

import { buyLight } from '../src/upgrade.js';
test('la mejora cuesta un sello, nunca deja saldo negativo y aumenta el efecto', () => {
  const guest = { sellos: 1, light: 0 };
  assert.equal(buyLight(guest), true); assert.equal(buyLight(guest), false);
  assert.equal(guest.sellos, 0); assert.equal(guest.light, 1);
  assert.notDeepEqual(encounter('boya', 42, 0).events, encounter('boya', 42, guest.light).events);
});
