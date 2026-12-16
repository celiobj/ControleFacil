export function roleFromToken(token) {
  if (!token) return null;
  try {
    const parts = token.split(".");
    if (parts.length !== 3) return null;
    const payload = JSON.parse(atob(parts[1].replace(/-/g, "+").replace(/_/g, "/")));
    return ["ADMIN", "INVESTIDOR", "CONSULTA"].includes(payload.role) ? payload.role : null;
  } catch {
    return null;
  }
}
