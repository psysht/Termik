export function defaultRDPSigningMode(isExisting: boolean, thumbprint: string | undefined): 'none' | 'global' {
  return !isExisting && Boolean(thumbprint?.trim()) ? 'global' : 'none';
}
