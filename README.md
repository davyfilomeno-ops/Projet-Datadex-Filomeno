# Datadex

Site Go permettant de rechercher des lancements spatiaux avec Launch Library 2.

## Organisation

- `controllers/` : reçoit les requêtes du navigateur et choisit la réponse.
- `helpers/` : contient les fonctions réutilisables pour rendre du HTML ou du JSON.
- `models/` : définit la forme des données manipulées par le projet.
- `routes/` : associe chaque URL à son contrôleur.
- `services/` : contient les règles du site et les appels à Launch Library 2.
- `templates/` : contient les pages HTML.
- `assets/` : contient le CSS et le JavaScript servis au navigateur.

## Lancer le site

```powershell
go run .
```

Le site est ensuite disponible sur `http://localhost:8080`.
