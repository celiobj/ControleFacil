const phase10ApiUrls = {
  nestjs: "http://127.0.0.1:3330",
  go: "http://127.0.0.1:3332",
};

export function resolveApiBaseUrl(mode, phase10Target, hostname, environment) {
  if (mode === "vps") {
    return "/api";
  }

  if (mode === "phase10") {
    const targetUrl = phase10ApiUrls[phase10Target];
    if (!targetUrl) {
      throw new Error("Phase 10 test mode requires VITE_PHASE10_API_TARGET=nestjs or go.");
    }
    return targetUrl;
  }

  return `http://${hostname}:${environment === "hml" ? 3001 : 3000}`;
}
