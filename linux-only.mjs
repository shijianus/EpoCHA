export function assertLinuxHost(platform = process.platform) {
  if (platform !== 'linux') throw new Error('BLOCKED: Linux required; Windows browser tests and deployment previews are prohibited.');
}
assertLinuxHost();
