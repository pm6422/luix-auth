import { connect } from "node:net";
import path from "path";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig, type Plugin } from "vite";

const BACKEND_PORT = 3051;
const BACKEND = `http://localhost:${BACKEND_PORT}`;

/**
 * Java applications offer HTTP/2 with "Upgrade: h2c" when they ask for a token. Node.js treats that
 * like a WebSocket and never answers, so these requests go to the backend without the offer.
 */
function http2OfferProxy(): Plugin {
  const skipped = ["upgrade", "connection", "http2-settings"];
  return {
    name: "http2-offer-proxy",
    configureServer(server) {
      server.httpServer?.on("upgrade", (req, socket, head) => {
        if (req.headers.upgrade !== "h2c") return;
        const headers = ["Connection: close"];
        for (let i = 0; i < req.rawHeaders.length; i += 2) {
          if (!skipped.includes(req.rawHeaders[i].toLowerCase())) {
            headers.push(`${req.rawHeaders[i]}: ${req.rawHeaders[i + 1]}`);
          }
        }
        const backend = connect(BACKEND_PORT, "localhost", () => {
          backend.write(
            `${req.method} ${req.url} HTTP/1.1\r\n${headers.join("\r\n")}\r\n\r\n`,
          );
          backend.write(head);
          socket.pipe(backend).pipe(socket);
        });
        backend.on("error", () => socket.destroy());
        socket.on("error", () => backend.destroy());
      });
    },
  };
}

export default defineConfig({
  plugins: [react(), tailwindcss(), http2OfferProxy()],
  resolve: {
    alias: {
      "@": path.resolve(import.meta.dirname, "./src"),
    },
  },
  server: {
    port: 3055,
    strictPort: true,
    proxy: {
      "/api": { target: BACKEND, changeOrigin: false },
      "/callback": { target: BACKEND, changeOrigin: false },
      "/oidc": { target: BACKEND, changeOrigin: false },
      "/.well-known": { target: BACKEND, changeOrigin: false },
    },
  },
});
