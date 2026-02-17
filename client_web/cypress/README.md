# Tests E2E avec Cypress

Ce dossier contient les tests end-to-end pour le client web de l'application AREA.

## 📋 Prérequis

- Node.js (>= 20.19.0)
- Cypress (installé automatiquement avec `npm install`)

## 🚀 Lancer les tests

### Mode interactif (avec interface graphique)

```bash
npm run test:e2e
```

Cette commande ouvre l'interface Cypress où vous pouvez :
- Sélectionner les tests à exécuter
- Voir l'exécution en temps réel
- Déboguer facilement avec le sélecteur de temps

### Mode headless (sans interface)

```bash
npm run test:e2e:headless
```

Idéal pour :
- CI/CD
- Exécution rapide
- Tests automatisés

### Mode CI (lance le serveur automatiquement)

```bash
npm run test:e2e:ci
```

Cette commande :
1. Démarre le serveur de développement
2. Attend qu'il soit prêt sur http://localhost:8081
3. Lance les tests en mode headless
4. Arrête le serveur

## 📁 Structure des tests

```
cypress/
├── e2e/                    # Tests end-to-end
│   ├── auth.cy.ts         # Tests d'authentification
│   ├── navigation.cy.ts   # Tests de navigation
│   ├── services.cy.ts     # Tests de la page services
│   └── area-creation.cy.ts # Tests de création d'AREA
├── support/
│   └── e2e.ts             # Commandes personnalisées et configuration
└── downloads/             # Fichiers téléchargés pendant les tests
```

## ✍️ Écrire de nouveaux tests

### Structure de base

```typescript
/// <reference types="cypress" />

describe('Nom de la fonctionnalité', () => {
  beforeEach(() => {
    // Code exécuté avant chaque test
    cy.visit('/page')
  })

  it('devrait faire quelque chose', () => {
    // Votre test ici
    cy.get('button').click()
    cy.contains('Succès').should('be.visible')
  })
})
```

### Commandes personnalisées disponibles

#### `cy.login(email, password)`
Connecte un utilisateur.

```typescript
cy.login('user@example.com', 'password123')
```

#### `cy.register(firstName, lastName, email, password)`
Inscrit un nouvel utilisateur.

```typescript
cy.register('John', 'Doe', 'john@example.com', 'password123')
```

#### `cy.logout()`
Déconnecte l'utilisateur actuel.

```typescript
cy.logout()
```

#### `cy.getByTestId(testId)`
Sélectionne un élément par son attribut `data-testid`.

```typescript
cy.getByTestId('submit-button').click()
```

## 🎯 Bonnes pratiques

### 1. Utiliser des sélecteurs data-testid

Au lieu de :
```typescript
cy.get('.btn-primary').click() // ❌ Fragile
```

Préférez :
```typescript
cy.getByTestId('submit-button').click() // ✅ Robuste
```

### 2. Éviter les tests dépendants

Chaque test doit être indépendant et pouvoir s'exécuter seul.

```typescript
// ❌ Mauvais : dépend du test précédent
it('se connecte', () => { /* ... */ })
it('crée un AREA', () => { /* suppose qu'on est connecté */ })

// ✅ Bon : chaque test est autonome
it('se connecte', () => { /* ... */ })
it('crée un AREA', () => {
  cy.login('user@example.com', 'password')
  // puis crée l'AREA
})
```

### 3. Utiliser beforeEach pour la configuration commune

```typescript
describe('Ma fonctionnalité', () => {
  beforeEach(() => {
    cy.login('user@example.com', 'password')
    cy.visit('/dashboard')
  })

  it('test 1', () => { /* ... */ })
  it('test 2', () => { /* ... */ })
})
```

### 4. Assertions claires

```typescript
// ✅ Assertions explicites
cy.get('button').should('be.visible')
cy.get('button').should('be.enabled')
cy.get('button').should('have.text', 'Soumettre')
```

### 5. Intercepter les requêtes API

```typescript
it('charge les services', () => {
  // Mock de l'API
  cy.intercept('GET', '/api/services', {
    statusCode: 200,
    body: [
      { id: 1, name: 'GitHub' },
      { id: 2, name: 'Discord' }
    ]
  }).as('getServices')

  cy.visit('/services')
  cy.wait('@getServices')
  
  cy.contains('GitHub').should('be.visible')
})
```

## 🐛 Débogage

### Mode debug

Utilisez `cy.debug()` ou `cy.pause()` dans vos tests :

```typescript
it('mon test', () => {
  cy.visit('/page')
  cy.debug() // Ouvre la console
  cy.get('button').click()
  cy.pause() // Met en pause l'exécution
})
```

### Screenshots et vidéos

Les screenshots sont automatiquement pris en cas d'échec (configurable dans `cypress.config.ts`).

## 📊 Configuration

La configuration se trouve dans `cypress.config.ts` :

```typescript
export default defineConfig({
  e2e: {
    baseUrl: 'http://localhost:8081',
    specPattern: 'cypress/e2e/**/*.cy.{js,jsx,ts,tsx}',
    supportFile: 'cypress/support/e2e.ts',
    video: false,
    screenshotOnRunFailure: true,
  },
})
```

## 🔗 Ressources

- [Documentation officielle Cypress](https://docs.cypress.io)
- [Best Practices Cypress](https://docs.cypress.io/guides/references/best-practices)
- [API Cypress](https://docs.cypress.io/api/table-of-contents)
