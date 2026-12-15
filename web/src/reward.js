// El recibo vive solo en la partida de demostración.
export function settleTrip(guest, trip) {
  if (trip.settled) return false;
  const amount = trip.won ? 3 : 1;
  trip.settled = true;
  guest.sellos += amount;
  guest.movements.push(amount);
  return true;
}
