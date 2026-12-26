export default {
  e2e: {
    baseUrl: process.env.CYPRESS_BASE_URL || 'http://127.0.0.1:5173',
    specPattern: 'web/cypress/e2e/**/*.cy.ts',
    expose: { apiUrl: process.env.CYPRESS_API_URL || 'http://127.0.0.1:8080' },
    supportFile: false,
    video: false,
    screenshotOnRunFailure: false,
  },
}
