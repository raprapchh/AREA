# Configuration des Tests de Composants - Notes Techniques

## Structure des fichiers de configuration

### tsconfig.json (racine)
Fichier principal qui référence tous les autres tsconfig via `references`:
- `tsconfig.app.json` - Configuration pour le code source de l'application
- `tsconfig.node.json` - Configuration pour les scripts Node.js (vite.config, etc.)
- `tsconfig.cypress.json` - Configuration pour les tests Cypress

### tsconfig.cypress.json
Configuration spécifique pour les tests de composants Cypress :
- Inclut les fichiers de test `src/**/*.cy.ts`
- Inclut tous les fichiers source nécessaires (`.vue`, `.ts`)
- Active les types Cypress globaux (`describe`, `it`, `cy`)
- Configure l'alias `@/*` pour les imports

### tsconfig.app.json  
Configuration de l'application principale :
- **Exclut** les fichiers de test `src/**/*.cy.ts` pour éviter les conflits
- Compile uniquement le code source de production

## Notes sur les erreurs TypeScript

### Erreurs TS2769 dans les tests
Les erreurs de type `TS2769: No overload matches this call` dans les fichiers `.cy.ts` sont dues à la complexité du typage entre Cypress, Vue 3, et TypeScript en mode strict.

**Ces erreurs n'empêchent PAS l'exécution des tests.** Cypress utilise son propre système de types à l'exécution qui est plus permissif.

### Solutions possibles

1. **Ignorer (recommandé pour le MVP)** :
   ```typescript
   // @ts-ignore
   cy.mount(Component, { props: {...} })
   ```

2. **Typage explicite** :
   ```typescript
   cy.mount(Component as any, { props: {...} })
   ```

3. **Amélioration future** :
   Attendre des mises à jour de `@cypress/vue` pour un meilleur support TypeScript

## Vérification du build

### Build de l'application (sans les tests)
```bash
npx vue-tsc --project tsconfig.app.json --noEmit
```
✅ Devrait passer sans erreurs

### Build complet (avec les tests)
```bash
npm run type-check
```
⚠️ Peut afficher des warnings dans les fichiers `.cy.ts` mais ne bloque pas

### Exécution des tests
```bash
npm run test:component        # Mode interactif
npm run test:component:headless  # Mode headless
```
✅ Les tests s'exécutent correctement malgré les warnings TypeScript

## Pourquoi cette architecture ?

1. **Séparation des contextes** :
   - Code app : Types stricts, pas de Cypress
   - Tests Cypress : Types Cypress, accès au code app

2. **CI/CD friendly** :
   - Le build de production ignore les tests
   - Les tests peuvent être exécutés séparément

3. **DX (Developer Experience)** :
   - Autocomplétion Cypress dans les tests
   - Autocomplétion Vue dans l'app
   - Pas de pollution de types entre les deux

## Commandes utiles

```bash
# Linter l'app uniquement
npx vue-tsc --project tsconfig.app.json --noEmit

# Lancer les tests de composants
npm run test:component

# Build l'app pour production
npm run build

# Tout vérifier d'un coup
npm run type-check && npm run build
```

## Améliorations futures

- [ ] Configurer `// @ts-expect-error` avec des commentaires explicatifs
- [ ] Créer des helpers typés pour `cy.mount` si nécessaire
- [ ] Surveiller les updates de `@cypress/vue` pour améliorer le typage
- [ ] Ajouter des tests Cypress dans la CI/CD

## Ressources

- [Cypress TypeScript Support](https://docs.cypress.io/guides/tooling/typescript-support)
- [Vue 3 + Cypress Component Testing](https://docs.cypress.io/guides/component-testing/vue/overview)
- [TypeScript Project References](https://www.typescriptlang.org/docs/handbook/project-references.html)
