<template>
  <router-view></router-view>
</template>

<script lang="ts" setup>
import { useRoute } from "vue-router";
import { useContainerStore } from "@/stores/container";

const { theme } = useResolvedTheme();

// Inside the VegeCoop portal: tell it which container is open, so it can link to that system's tickets
if (window.self !== window.top) {
  const route = useRoute();
  const containers = useContainerStore();
  watchEffect(() => {
    const id = route.name === "/container/[id]" ? String(route.params.id) : null;
    const name = id ? (containers.findContainerById(id)?.name ?? null) : null;
    window.parent.postMessage({ vc: "showing", tool: "logs", key: name }, "*");
  });
}
watchEffect(() => {
  if (smallerScrollbars.value) {
    document.documentElement.classList.add("has-custom-scrollbars");
  } else {
    document.documentElement.classList.remove("has-custom-scrollbars");
  }

  document
    .querySelector('meta[name="theme-color"]')
    ?.setAttribute("content", theme.value == "dark" ? "#121212" : "#F5F5F5");
  document.documentElement.setAttribute("data-theme", theme.value);
});
</script>
<style>
html.has-custom-scrollbars {
  ::-webkit-scrollbar {
    width: 8px;
    display: content;
  }

  ::-webkit-scrollbar-thumb {
    background-color: rgba(128, 128, 128, 0.33);
    outline: 1px solid slategrey;
    border-radius: 4px;
  }

  ::-webkit-scrollbar-thumb:active {
    background-color: #777;
  }

  ::-webkit-scrollbar-track {
    background-color: transparent;
  }

  ::-webkit-scrollbar-track:hover {
    background-color: rgba(64, 64, 64, 0.33);
  }

  section main {
    scrollbar-color: #353535 transparent;
    scrollbar-width: thin;
  }
}
</style>
