"use strict";
window.solveQuestionProof = async function (spec, signal) {
  if (![10, 12, 14].includes(spec.bits) || typeof spec.nonce !== "string" || spec.nonce.length > 128) throw Error("Invalid proof parameters");
  const encoder = new TextEncoder();
  const zeroBytes = Math.floor(spec.bits / 8);
  for (let n = 0; n < 10000000; n++) {
    signal.throwIfAborted();
    const hash = new Uint8Array(await crypto.subtle.digest("SHA-256", encoder.encode(spec.nonce + ":" + n)));
    if (hash.subarray(0, zeroBytes).every(byte => byte === 0) && (hash[zeroBytes] >> (8 - spec.bits % 8)) === 0) return String(n);
    if (n % 128 === 0) await new Promise(resolve => setTimeout(resolve, 0));
  }
  throw Error("Preparation took too long. Please try again.");
};
