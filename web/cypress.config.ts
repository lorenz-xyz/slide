import { defineConfig } from "cypress";

export default defineConfig({
  projectId: 'djscoy',
  e2e: {
    supportFile: false,
    setupNodeEvents(on, config) {
      // implement node event listeners here
    },
  },
});
