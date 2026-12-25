function base64URLToBuffer(input: string): ArrayBuffer {
  const padded = input.replace(/-/g, "+").replace(/_/g, "/");
  const padLen = (4 - (padded.length % 4)) % 4;
  const binary = atob(padded + "=".repeat(padLen));
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i);
  }
  return bytes.buffer;
}

function bufferToBase64URL(buf: ArrayBuffer): string {
  const bytes = new Uint8Array(buf);
  let binary = "";
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i]);
  }
  return btoa(binary).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

/**
 * Runs browser WebAuthn credential creation from go-webauthn JSON options and returns a JSON-serializable attestation payload.
 */
export async function runPasskeyRegistration(options: {
  publicKey: Record<string, unknown>;
}): Promise<Record<string, unknown>> {
  const pk = { ...options.publicKey } as Record<string, unknown>;
  pk.challenge = base64URLToBuffer(String(pk.challenge));

  const user = { ...(pk.user as Record<string, unknown>) };
  user.id = base64URLToBuffer(String(user.id));
  pk.user = user;

  if (Array.isArray(pk.excludeCredentials)) {
    pk.excludeCredentials = pk.excludeCredentials.map((item) => {
      const c = item as Record<string, unknown>;
      return { ...c, id: base64URLToBuffer(String(c.id)) };
    });
  }

  const cred = (await navigator.credentials.create({
    publicKey: pk as unknown as PublicKeyCredentialCreationOptions,
  })) as PublicKeyCredential | null;
  if (!cred) {
    throw new Error("未完成 Passkey 创建");
  }
  const resp = cred.response as AuthenticatorAttestationResponse;
  return {
    id: cred.id,
    rawId: bufferToBase64URL(cred.rawId),
    type: cred.type,
    response: {
      attestationObject: bufferToBase64URL(resp.attestationObject),
      clientDataJSON: bufferToBase64URL(resp.clientDataJSON),
      transports:
        typeof resp.getTransports === "function" ? resp.getTransports() : [],
    },
  };
}

/**
 * Runs browser WebAuthn credential assertion from go-webauthn JSON options and returns a JSON-serializable assertion payload.
 */
export async function runPasskeyAssertion(options: {
  publicKey: Record<string, unknown>;
}): Promise<Record<string, unknown>> {
  const pk = { ...options.publicKey } as Record<string, unknown>;
  pk.challenge = base64URLToBuffer(String(pk.challenge));

  if (Array.isArray(pk.allowCredentials)) {
    pk.allowCredentials = pk.allowCredentials.map((item) => {
      const c = item as Record<string, unknown>;
      return { ...c, id: base64URLToBuffer(String(c.id)) };
    });
  }

  const cred = (await navigator.credentials.get({
    publicKey: pk as unknown as PublicKeyCredentialRequestOptions,
  })) as PublicKeyCredential | null;
  if (!cred) {
    throw new Error("未完成 Passkey 验证");
  }
  const resp = cred.response as AuthenticatorAssertionResponse;
  return {
    id: cred.id,
    rawId: bufferToBase64URL(cred.rawId),
    type: cred.type,
    response: {
      authenticatorData: bufferToBase64URL(resp.authenticatorData),
      clientDataJSON: bufferToBase64URL(resp.clientDataJSON),
      signature: bufferToBase64URL(resp.signature),
      userHandle: resp.userHandle ? bufferToBase64URL(resp.userHandle) : null,
    },
  };
}
