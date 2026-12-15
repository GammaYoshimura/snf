export function buyLight(guest) {
  if (guest.sellos < 1) return false;
  guest.sellos -= 1;
  guest.light += 1;
  return true;
}
