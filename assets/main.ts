import "./main.css";
import { createApp, App as VueApp } from "vue";
import App from "./App.vue";
import { lightTheme } from "@/stores/settings";

// Inside the VegeCoop portal: use the portal's light/dark theme (?vc_theme=)
const portalTheme = new URLSearchParams(location.search).get("vc_theme");
if (portalTheme === "dark" || portalTheme === "light") {
  lightTheme.value = portalTheme;
}

const app = createApp(App);
// Specs live next to the modules they cover, and an eager glob would drag vitest into the entry chunk.
Object.values(
  import.meta.glob<{ install: (app: VueApp) => void }>(["./modules/*.ts", "!./modules/*.spec.ts"], {
    eager: true,
  }),
).forEach((i) => i.install?.(app));
app.mount("#app");

if ("serviceWorker" in navigator) {
  navigator.serviceWorker.register(withBase("/sw.js"));
}
