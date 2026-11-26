import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "uscreen",
  identifier: "com.idtusky.uscreen",
  version: "0.1.0",
  copyright: "© 2026 idtusky",
  // `mygo dev` runs devCommand and loads devUrl; `mygo build` runs
  // buildCommand and embeds frontendDist into the app.
  devUrl: "http://127.0.0.1:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
  // Automatic updates (optional). Generate the keys with `mygo keygen`, add
  // the public key here, and put the private key in the CI secret
  // MYGO_UPDATER_PRIVATE_KEY; see https://mygo.run/zh/docs/updates
  // updates: {
  //   publicKey: "…the contents of mygo-update.pub…",
  //   github: "idtusky/uscreen",
  // },
  // Phones: `mygo dev -platform ios` and `-platform android` run the app on a
  // simulator, an emulator or a device (`mygo devices` lists them, and
  // `mygo doctor` tells what is missing). What devices and stores need:
  // ios: { team: "ABCDE12345", infoPlist: { NSCameraUsageDescription: "Scan receipts." } },
  // android: { keystore: "upload.jks", keyAlias: "upload", permissions: ["CAMERA"] },
});
