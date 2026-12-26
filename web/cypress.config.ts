import { defineConfig } from "cypress";

export default defineConfig({
  projectId: 'djscoy',
  e2e: {
    baseUrl: process.env.CYPRESS_BASE_URL || 'http://localhost:5173',
    specPattern: 'cypress/e2e/**/*.cy.ts',
    expose: { apiUrl: process.env.CYPRESS_API_URL || 'http://localhost:8080' },
    supportFile: false,
    setupNodeEvents(on, config) {
      // implement node event listeners here
    },
  },
});
