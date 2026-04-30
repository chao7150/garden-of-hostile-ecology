export const GRID_SIZE = 20;
export const GRID_CELL_COUNT = GRID_SIZE * GRID_SIZE;

const IPV4_SPACE = 0x100000000;

function ipToInt(ip: string): number {
  const parts = ip.split(".").map(Number);
  if (parts.length !== 4) return 0;

  return (
    ((parts[0] << 24) | (parts[1] << 16) | (parts[2] << 8) | parts[3]) >>> 0
  );
}

export function ipToIndex(ip: string): number {
  const ipInt = ipToInt(ip);
  const index = Math.floor(ipInt / (IPV4_SPACE / GRID_CELL_COUNT));

  if (index < 0 || index >= GRID_CELL_COUNT) {
    return 0;
  }

  return index;
}