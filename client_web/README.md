# client_web

This template should help get you started developing with Vue 3 in Vite.

## Recommended IDE Setup

[VSCode](https://code.visualstudio.com/) + [Volar](https://marketplace.visualstudio.com/items?itemName=Vue.volar) (and disable Vetur).

## Type Support for `.vue` Imports in TS

TypeScript cannot handle type information for `.vue` imports by default, so we replace the `tsc` CLI with `vue-tsc` for type checking. In editors, we need [Volar](https://marketplace.visualstudio.com/items?itemName=Vue.volar) to make the TypeScript language service aware of `.vue` types.

## Customize configuration

See [Vite Configuration Reference](https://vite.dev/config/).

## Project Setup

```sh
npm install
```

### Compile and Hot-Reload for Development

```sh
npm run dev
```

### Type-Check, Compile and Minify for Production

```sh
npm run build
```

## Tests E2E avec Cypress

Ce projet utilise Cypress pour les tests end-to-end.

### Lancer les tests

**Mode interactif (avec interface graphique) :**
```sh
npm run test:e2e
```

**Mode headless (sans interface) :**
```sh
npm run test:e2e:headless
```

**Mode CI (lance le serveur automatiquement) :**
```sh
npm run test:e2e:ci
```

## Tests unitaires de composants avec Cypress

Ce projet utilise également Cypress Component Testing pour tester les composants Vue isolément.

### Lancer les tests de composants

**Mode interactif (recommandé pour le développement) :**
```sh
npm run test:component
```

**Mode headless (pour CI/CD) :**
```sh
npm run test:component:headless
```

### Documentation complète

Pour plus d'informations sur l'écriture et l'exécution des tests :
- **Tests E2E :** [cypress/README.md](./cypress/README.md) - Guide complet des tests end-to-end
- **Tests de composants :** [cypress/COMPONENT_TESTING.md](./cypress/COMPONENT_TESTING.md) - Guide des tests unitaires
- [Documentation Cypress](https://docs.cypress.io)

### Structure des tests

- `cypress/e2e/` - Tests end-to-end
- `src/**/*.cy.ts` - Tests unitaires de composants
- `cypress/fixtures/` - Données de test
- `cypress/support/` - Commandes personnalisées et configuration
