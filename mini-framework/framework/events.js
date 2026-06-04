export function attachEvent(type, callback) {
  return {
    [type]: callback
  }
}
