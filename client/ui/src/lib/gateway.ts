export async function getCurrentGateway() {
  return (await window.__nagareUIBindings?.kv.get("nagare:gateway")) ?? "";
}
