import path from "node:path";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig(({ mode }) => {
  const isConsole = mode === "console";
  const target = isConsole ? "http://localhost:3012" : "http://localhost:3011";

  return {
    root: path.resolve(
      import.meta.dirname,
      isConsole ? "entries/console" : "entries/experience",
    ),
    publicDir: path.resolve(import.meta.dirname, "public"),
    base: "/",
    plugins: [react(), tailwindcss()],
    resolve: {
      alias: {
        "@": path.resolve(import.meta.dirname, "src"),
      },
    },
    build: {
      outDir: path.resolve(
        import.meta.dirname,
        isConsole ? "dist/console" : "dist/experience",
      ),
      emptyOutDir: true,
    },
    server: {
      port: isConsole ? 3014 : 3013,
      proxy: isConsole
        ? {
            "/api": { target, changeOrigin: false },
          }
        : {
            "/api": { target, changeOrigin: false },
            "/oidc": { target, changeOrigin: false },
            "/interaction": { target, changeOrigin: false },
            "/callback": { target, changeOrigin: false },
          },
    },
  };
});
