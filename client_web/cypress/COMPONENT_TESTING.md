# Tests de Composants Cypress

Ce projet utilise Cypress Component Testing pour tester les composants Vue 3 de manière isolée.

## 🚀 Lancer les tests

### Mode interactif (recommandé pour le développement)
```bash
npm run test:component
```
Cette commande ouvre l'interface Cypress où vous pouvez sélectionner et exécuter des tests individuels avec rechargement automatique.

### Mode headless (pour CI/CD)
```bash
npm run test:component:headless
```
Cette commande exécute tous les tests de composants en mode headless et génère un rapport.

## 📁 Structure des tests

Les tests de composants sont placés à côté des composants qu'ils testent :

```
src/
  components/
    ui/
      SearchBar.vue
      SearchBar.cy.ts       ← Test unitaire du composant SearchBar
      ServiceCard.vue
      ServiceCard.cy.ts     ← Test unitaire du composant ServiceCard
      EmptyState.vue
      EmptyState.cy.ts      ← Test unitaire du composant EmptyState
```

## ✍️ Écrire un test de composant

### Exemple basique

```typescript
import MyComponent from './MyComponent.vue'

describe('MyComponent', () => {
  it('renders correctly', () => {
    cy.mount(MyComponent, {
      props: {
        title: 'Hello World'
      }
    })
    
    cy.get('h1').should('contain', 'Hello World')
  })
})
```

### Tester les événements

```typescript
it('emits event on button click', () => {
  const onSubmit = cy.stub().as('submitHandler')
  
  cy.mount(MyComponent, {
    props: {
      onSubmit
    }
  })
  
  cy.get('button').click()
  cy.get('@submitHandler').should('have.been.calledOnce')
})
```

### Tester les slots

```typescript
it('renders custom slot content', () => {
  cy.mount(MyComponent, {
    slots: {
      default: '<p class="custom">Custom content</p>'
    }
  })
  
  cy.get('.custom').should('contain', 'Custom content')
})
```

### Tester v-model

```typescript
it('updates model value', () => {
  const onUpdate = cy.stub().as('updateHandler')
  
  cy.mount(MyComponent, {
    props: {
      modelValue: 'initial',
      'onUpdate:modelValue': onUpdate
    }
  })
  
  cy.get('input').type(' text')
  cy.get('@updateHandler').should('have.been.calledWith', 'initial text')
})
```

## 🎯 Bonnes pratiques

1. **Un fichier de test par composant** : Nommez-le `ComponentName.cy.ts`

2. **Tests isolés** : Chaque test doit être indépendant et ne pas dépendre de l'état d'autres tests

3. **Sélecteurs robustes** : Utilisez des sélecteurs stables (classes, data-cy, etc.)
   ```typescript
   // ❌ Éviter
   cy.get('div > div > button')
   
   // ✅ Préférer
   cy.get('.submit-button')
   cy.get('[data-cy="submit"]')
   ```

4. **Testez le comportement, pas l'implémentation** : Concentrez-vous sur ce que l'utilisateur voit et fait

5. **Cas limites** : Testez les erreurs, les états vides, les valeurs nulles, etc.

## 📚 Exemples de tests existants

- `src/components/ui/SearchBar.cy.ts` - Test d'un input avec v-model
- `src/components/ui/ServiceCard.cy.ts` - Test avec props conditionnelles et événements
- `src/components/ui/EmptyState.cy.ts` - Test avec slots multiples

## 🔧 Configuration

La configuration des tests de composants se trouve dans :
- `cypress.config.ts` - Configuration principale Cypress
- `cypress/support/component.ts` - Setup global pour les tests de composants
- `tsconfig.cypress.json` - Configuration TypeScript pour Cypress

## 🆚 Tests E2E vs Tests de Composants

| Tests E2E | Tests de Composants |
|-----------|---------------------|
| Testent l'application complète | Testent des composants isolés |
| Plus lents | Très rapides |
| Détectent les problèmes d'intégration | Détectent les bugs de logique |
| `cypress/e2e/**/*.cy.ts` | `src/**/*.cy.ts` |
| `npm run test:e2e` | `npm run test:component` |

## 📖 Ressources

- [Cypress Component Testing](https://docs.cypress.io/guides/component-testing/overview)
- [Cypress Vue Guide](https://docs.cypress.io/guides/component-testing/vue/overview)
- [Best Practices](https://docs.cypress.io/guides/references/best-practices)
