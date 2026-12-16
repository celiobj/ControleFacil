import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig(({ mode }) => ({
  plugins: [react()],
  envDir: mode === "phase10" || mode === "vps" ? false : undefined,
}));
