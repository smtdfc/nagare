export async function getAuthToken() {
  const token = await window.__nagareUIBindings?.kv.get("nagare:token")!;
  if (typeof token !== "string") {
    return null;
  } else {
    if (token.trim().length === 0) return null;

    return token.trim();
  }
}
