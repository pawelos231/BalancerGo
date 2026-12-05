import type { Interfaces } from './types.ts';

export const interfaceSides = ['client', 'backend'] as const;
export const interfaceDirections = ['rx', 'tx'] as const;
export type InterfaceSide = typeof interfaceSides[number];
export type InterfaceDirection = typeof interfaceDirections[number];

export function interfaceLabel(side: InterfaceSide, direction: InterfaceDirection): string {
  return `${side === 'client' ? 'Client' : 'Backend'} interface ${direction.toUpperCase()}`;
}

export function mapInterfaces<T, U>(
  resources: Interfaces<T>, map: (resource: T, side: InterfaceSide, direction: InterfaceDirection) => U,
): Interfaces<U> {
  return {
    client: { rx: map(resources.client.rx, 'client', 'rx'), tx: map(resources.client.tx, 'client', 'tx') },
    backend: { rx: map(resources.backend.rx, 'backend', 'rx'), tx: map(resources.backend.tx, 'backend', 'tx') },
  };
}

export function interfaceEntries<T>(resources: Interfaces<T>) {
  return interfaceSides.flatMap(side => interfaceDirections.map(direction => ({
    id: `${side}:${direction}`, side, direction,
    label: interfaceLabel(side, direction), resource: resources[side][direction],
  })));
}

export function validInterfaces(value: unknown, check: (resource: unknown) => boolean): boolean {
  if (value === null || typeof value !== 'object' || Array.isArray(value)) return false;
  const resources = value as Record<string, unknown>;
  return interfaceSides.every(side => {
    const endpoint = resources[side];
    if (endpoint === null || typeof endpoint !== 'object' || Array.isArray(endpoint)) return false;
    return interfaceDirections.every(direction => check((endpoint as Record<string, unknown>)[direction]));
  });
}
