# UpcycleConnecte
Cette application met en relation des particuliers , professionels et  salariés autour de l'upcycling : 
- annonces de dons et de ventes
- dépôts d'objets dans des conteneurs
- formations
- évènements
- suivi des prokets
L'application est composée d'une API GO et de quatre espaces web : particulier, professionnel, salarié, admin (back-office)

## Technologies

- API => Go et framework Gin
- Accès aux données => GORM (ORM), SQLite
- Authentification => JWT (HS256), mdp hachés avec bcrypt
- Paiement => Stripe Checkout en mode test
- Documents => PDF générés avec gofpdf, codes-barres Code 128 
- Front => HTML, Javascript, Bootstrap
- Déploiement => Docker , docker-compose, Nginx 

## Démonstration en ligne 

- Site : http://88.99.199.41
- Back-office : http://88.99.199.41/admin
- Réécriture d'URL gérée par Nginx (`/` → `/static/`, `/admin` → `/static/admin html`...)
- Pages d'erreurs personnalisés : 404,502,503,504
- Le site est en HTTP : HTTPS dans les limites 

### Comptes de démonstration
Admin : yharifadja@gmail.com AZERTY098
Salarié : sal@test.fr AZERTY098
Professionnel : pro@test.fr AZERTY098
Particulier : par@test.fr AZERTY098

### Paiement de test 
- Carte 4242 42424 42424 42424
- Date : n'importe quelle date future
- CVC : 3 chiffres

## Installation

Prérequis : Docker

1. Clôner le dépôt
2. Copier variables.env.exemple en variables.env et renseignez les variables
3. Lancer ./install.sh
4. Ouvrir http://localhost

### Variables d'environnement

JWT_SECRET => clé de signature des jetons
STRIPE_SECRET => Clé secrète Stripe
URL_FRONT => URL publique du site
GIN_MODE=> release en production 
DB_PATH => Chemin de la base SQLite (défini dans docker-compose) 

## Architecture
- main.go => routes et middlewares
- models.go => modèles GORM
- static/ => pages HTML/JS des quatres espaces et fichiers de langues
- nginx/ => configuration du reverse proxy et des pages d'erreur
- DockerFile , docker-compose.yml, install.sh = > packaging et déploiement

## Fonctionnalités par espace 

### Particulier 
- Dépôt d'annonces (don ou vente), validées par l'admin,
- Demande de dépôt dans un conteur : après validation, réception d'un code d'ouverte et d'un code barre (image / PDF)
- Catalgoe de formation et d'évènements avec achat 
- Plannig personnel
- Notifications reçues par l'admin
- Projet d'upcycling 
- Tutoriel affiché à la premiere connexion

### Professionnel
- Consultation des annonces et deamndes de récupération
- Récupération d'obkets dans les conteneurs grâce au code barre
- Abonnement 
- Suivi de ses projets
- Accès aux factures en PDF


### Salarié
- Création et animation de formations et d'évènements
- Consultation du planning

### Admin
- Gestion des user
- Gestion et validation des annonces
- Gestion et validation des conteneurs 
- Envoi de notifications à un user ou à tous les user d'un rôle
- Gestion des formations et des évènements 

## Fonctionnalités transversales
- Multilingue 
- Documents PDF 
- Paiement Stripe 

## Sécurité 
- Mots de passe hachés (bcrypt), jetons JWT signés
- Contrôle d'accès grâce aux middlewares
- Vérification du propriétaire avant modification ou suppression (annonce,..)
- Secrets dans variables.env donc exclu de Git

## Limites connues
- HTTP uniquement
- Traduction paretielle
- Notifications push et mail
- Abonnement : paiement et renouvellement mensuel non automatisés

## Evolution possible
- Page admin "abonnements à renouveler"
- Renouvellement automatique mensuel
- Projets de la communauté mis en avant
- HTTPS 
- Tableaux de bord avancés, gestion financière admin
- Remboursements
- Contrats
- Publicités

