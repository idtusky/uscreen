import { defineConfig } from "vite";

export default defineConfig({
  server: {
    // The app loads this address during `mygo dev` (devUrl in mygo.json).
    // Listen on IPv4: WKWebView resolves localhost to 127.0.0.1, which Vite's
    // IPv6-only default listener would refuse.
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    // The development app and the packaged builds are not the page's.
    watch: { ignored: ["**/.mygo/**", "**/build/**"] },
  },
});
