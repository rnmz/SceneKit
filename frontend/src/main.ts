import { createApp } from "vue";
import { createPinia } from "pinia";

import App from "./App.vue";
import { useEditorStore } from "./stores/editor";
import "./style.css";

const pinia = createPinia();
const app = createApp(App);
app.use(pinia);
useEditorStore(pinia).initTheme();
app.mount("#app");
