package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/stripe/stripe-go/v82"

	"math"
	"math/rand"

	"image/png"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jung-kurt/gofpdf"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
)

// variable globale qui va contenir la connexion à la base
var db *gorm.DB

func main() {
	godotenv.Load("variables.env")

	stripe.Key = os.Getenv("STRIPE_SECRET")
	if stripe.Key == "" {
		log.Fatal("Erreur")
	}
	log.Println("clé chargé correctement ")
	cleSecrete = []byte(os.Getenv("JWT_SECRET"))
	if len(cleSecrete) < 16 {
		log.Fatal("JWT_SECRET manquant ou trop court")
	}
	var err error
	//ouvre ou crée la BDD SQLite (chemin lu dans DB_PATH, sinon novarem.db)
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "novarem.db"
	}
	db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		panic("Impossible de se connecter à la BDD")
	}

	//si la utilisateur n'existe pas dans novarem.db elle crée automatiquement une table correspondante
	db.AutoMigrate(&Utilisateur{})
	db.AutoMigrate(&CategoriePrestation{})
	db.AutoMigrate(&Prestation{})
	db.AutoMigrate(&Evenement{})
	db.AutoMigrate(&Annonce{})
	db.AutoMigrate(&Conseil{})
	db.AutoMigrate(&Inscription{})
	db.AutoMigrate(&DepotConteneur{})
	db.AutoMigrate(&DemandeRecuperation{})
	db.AutoMigrate(&Transaction{})
	db.AutoMigrate(&Formation{})
	db.AutoMigrate(&DemandeAnnonce{})
	db.AutoMigrate(&Reservation{})
	db.AutoMigrate(&Facture{})
	db.AutoMigrate(&Actualite{})
	db.AutoMigrate(&SujetForum{})
	db.AutoMigrate(&MessageForum{})
	db.AutoMigrate(&Notification{})
	db.AutoMigrate(&Projet{})
	db.AutoMigrate(&Abonnement{})

	fmt.Println("BDD table Utilisateur créée avec succès")

	//créer le serveur Gin:
	r := gin.Default()

	//dis a gin tous les fichiers du dossier courant ./ sont accessible via static donc ça permet a index de charger app via script . L'autre c'est lorsque quon va a la racine du site / on tombe sur index.html
	r.Static("/static", "./static")
	r.StaticFile("/", "./static/index.html")

	//quand q

	r.GET("/utilisateurs", authAdmin(), getUtilisateurs)
	r.POST("/utilisateurs", authAdmin(), creerUtilisateur)
	r.PUT("/utilisateurs/:id", authAdmin(), modifierUtilisateur)
	r.DELETE("/utilisateurs/:id", authAdmin(), supprimerUtilisateur)
	r.POST("/login", login)
	r.POST("/register", register)

	r.GET("/categoriePresta", getCategories)
	r.POST("/categoriePresta", authAdmin(), creerCategorie)
	r.PUT("/categoriePresta/:id", authAdmin(), modifierCategorie)
	r.DELETE("/categoriePresta/:id", authAdmin(), supprimerCategorie)

	r.GET("/prestations", getPrestation)
	r.POST("/prestations", authAdmin(), creerPrestation)
	r.PUT("/prestations/:id", authAdmin(), modifierPrestation)
	r.DELETE("/prestations/:id", authAdmin(), supprimerPrestation)

	r.GET("/evenements", getEvenement)
	r.POST("/evenements", authAdminOuSalarie(), creerEvenement)
	r.PUT("/evenements/:id", authAdminOuSalarie(), modifierEvenement)
	r.DELETE("/evenements/:id", authAdminOuSalarie(), supprimerEvenement)
	r.GET("/evenements/:id/places", getPlacesEvenement)

	r.GET("/catalogue", getCatalogue)
	r.GET("/annonces", authAdmin(), getAnnonce)
	r.GET("/mesannonces", authConnecte(), getMesAnnonces)
	r.POST("/annonces", authConnecte(), creerAnnonce)
	r.PUT("/annonces/:id", authConnecte(), modifierAnnonce)
	r.DELETE("/annonces/:id", authConnecte(), supprimerAnnonce)
	r.PUT("/annonces/:id/statut", authAdmin(), changerStatutAnnonces)

	r.GET("/profil", authConnecte(), getProfile)
	r.PUT("/profil", authConnecte(), modifierProfil)
	r.GET("/score", authConnecte(), getScore)

	r.PUT("/tutoriel-vu", authConnecte(), tutorielVU)

	r.GET("/conseils", getConseils)
	r.POST("/conseils", authAdminOuSalarie(), creerConseil)
	r.DELETE("/conseils/:id", authAdminOuSalarie(), supprimerConseil)
	r.PUT("/conseils/:id", authAdminOuSalarie(), modifierConseil)

	r.GET("/actualites", getActualites)
	r.POST("/actualites", authAdminOuSalarie(), creerActualite)
	r.PUT("/actualites/id", authAdminOuSalarie(), modifierActualite)
	r.DELETE("/actualites/:id", authAdminOuSalarie(), supprimerActualite)

	r.POST("/inscriptions", authConnecte(), sInscrire)
	r.GET("/mes-inscriptions", authConnecte(), getMesInscriptions)

	r.GET("/depotconteneurs", authAdmin(), getConteneur)
	r.GET("/depotmesconteneurs", authConnecte(), getmesConteneur)
	r.PUT("/depotconteneurs/:id", authAdmin(), modifierConteneur)
	r.DELETE("/depotconteneurs/:id", authConnecte(), supprimerConteneur)

	r.GET("/conteneur/:id/pdf", authConnecte(), genererPDFConteneur)
	r.GET("/demandes-recuperation", authAdmin(), getDemandesRecuperation)
	r.GET("/conteneur/:id/code-barres", authConnecte(), afficherCodeBarres)

	r.GET("/professionnel/mes-demandes", authConnecte(), authProfessionnel(), getMesDemandesPro)
	r.PUT("/professionnel/demandes/:id/recuperer", authConnecte(), authProfessionnel(), confirmerRecuperation)

	r.POST("/formations", authAdminOuSalarie(), creerFormation)
	r.GET("/formations", getFormations)
	r.PUT("/formations/:id/validation", authAdmin(), validerFormation)
	r.GET("/admin/formations", authAdmin(), getToutesFormations)
	r.GET("/mes-formations", authAdminOuSalarie(), getMesFormations)

	r.POST("/paiement/:type/:id", authConnecte(), payerElement)
	r.GET("/paiement/succes", paiementSucces)
	r.GET("/paiement/annulation", paiementAnnulation)

	r.POST("/professionnel/demandes-annonces", authConnecte(), authProfessionnel(), creerDemandeAnnonce)
	r.GET("/mes-demandes-annonces", authConnecte(), getMesDemandesAnnonces)
	r.PUT("/demandes-annonces/:id", authConnecte(), repondreDemandeAnnonce)
	r.GET("/professionnel/mes-demandes-annonces", authConnecte(), authProfessionnel(), getMesDemandesAnnoncesPro)

	r.GET("/admin/demandes-annonces", authAdmin(), getDemandesAnnoncesAdmin)

	r.POST("/reservations", authConnecte(), creerReservation)
	r.GET("/mes-reservations", authConnecte(), getMesReservations)

	r.GET("/factures", authConnecte(), getMesFactures)
	r.GET("/factures/:id/pdf", authConnecte(), telechargerFacture)

	r.GET("/forum/sujets", authConnecte(), getTousLesSujets)
	r.POST("/forum/sujets", authConnecte(), creerSujet)
	r.GET("/forum/sujets/:id/messages", authConnecte(), SujetMessage)
	r.POST("/forum/sujets/:id/messages", authConnecte(), repondreMessage)
	r.DELETE("/forum/messages/:id", authAdminOuSalarie(), modererforum)

	r.GET("/impact", authConnecte(), getImpact)

	r.GET("/langues", getLangues)

	r.POST("/admin/notifications", authAdmin(), envoyerNotification)
	r.GET("/notifications", authConnecte(), getMesNotifications)
	r.PUT("/notifications/:id/lu", authConnecte(), marquerNotificationLue)

	r.GET("/projets", authConnecte(), getMesProjets)
	r.POST("/projets", authConnecte(), creerProjet)
	r.PUT("/projets/:id", authConnecte(), modifierProjet)
	r.DELETE("/projets/:id", authConnecte(), supprimerProjet)

	r.GET("/abonnement", authConnecte(), authProfessionnel(), getMonAbonnement)
	r.POST("/abonnement", authConnecte(), authProfessionnel(), choisirAbonnement)
	r.DELETE("/abonnement", authConnecte(), authProfessionnel(), resilierAbonnement)

	r.GET("/admin/abonnements", authAdmin(), getMonAbonnementsAdmin)
	r.GET("/admin/factures", authAdmin(), getFacturesAdmin)

	r.GET("/projets/en-avant", authConnecte(), getProjetsEnAvant)

	r.GET("/admin/finances", authAdmin(), getFinances)

	r.GET("/tableau-bord", authConnecte(), authProfessionnel(), getTableauBord)

	r.Run(":8080")
}

func getUtilisateurs(c *gin.Context) {
	var utilisateurs []Utilisateur
	db.Find(&utilisateurs)
	for i := range utilisateurs {
		utilisateurs[i].MotDePasse = ""
	}
	c.JSON(http.StatusOK, utilisateurs)
}

func creerUtilisateur(c *gin.Context) {
	var nouvel Utilisateur
	//prend le JSOn envoyé par le front et le transofme en struct Utilisateurs
	if err := c.ShouldBindJSON(&nouvel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrects"})
		return
	}

	if nouvel.MotDePasse == "" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "mot de passe vide"})
		return
	}

	nouvel.ID = 0
	nouvel.Actif = true

	//transorme le mdp  en hash
	hash, err := bcrypt.GenerateFromPassword([]byte(nouvel.MotDePasse), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "erreur de hachage"})
		return
	}

	//on remplace le mdp en clair par le mdp hashé
	nouvel.MotDePasse = string(hash)

	//insere le user dans la BDD si ok code 201
	if err := db.Create(&nouvel).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"erreur": "cet email est déjà utilisé"})
		return
	}
	nouvel.MotDePasse = ""
	c.JSON(http.StatusCreated, nouvel)
}

type ModifierUser struct {
	Nom        string `json:"nom"`
	Email      string `json:"email"`
	MotDePasse string `json:"mot_de_passe"`
	Role       string `json:"role"`
	Actif      *bool  `json:"actif"`
}

func modifierUtilisateur(c *gin.Context) {
	//recupere l'id present dans l'URL
	id := c.Param("id")

	var utilisateur Utilisateur
	//cherche le user qui correspond à l'id si rien trouuvé = erreur et on renvoit 404
	if err := db.First(&utilisateur, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "utilisateur introuvable"})
		return
	}
	ancienMotDePAsse := utilisateur.MotDePasse

	var input ModifierUser
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}

	if input.MotDePasse == "" {
		input.MotDePasse = ancienMotDePAsse
	} else {
		hash, err := bcrypt.GenerateFromPassword([]byte(input.MotDePasse), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"erreur": "erreur de hachage"})
			return
		}
		input.MotDePasse = string(hash)
	}

	//ici on chareg d'abord l'utilisateur existsnat et apres on applique les nouvelles donned grace shouldbindjson
	utilisateur.Nom = input.Nom
	utilisateur.Email = input.Email
	utilisateur.Role = input.Role
	utilisateur.MotDePasse = input.MotDePasse
	if input.Actif != nil {
		utilisateur.Actif = *input.Actif
	}

	if err := db.Save(&utilisateur).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "erreur de modification"})
		return
	}
	utilisateur.MotDePasse = ""
	c.JSON(http.StatusOK, utilisateur)
}

func supprimerUtilisateur(c *gin.Context) {
	id := c.Param("id")

	if err := db.Delete(&Utilisateur{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "suppression impossible"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "utilisateur supprimé"})
}

type RegisterInput struct {
	Nom        string `json:"nom"`
	Email      string `json:"email"`
	MotDePasse string `json:"mot_de_passe"`
}

func register(c *gin.Context) {
	var in RegisterInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incoreectes"})
		return
	}
	if in.Nom == "" || in.Email == "" || len(in.MotDePasse) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "nom, email et mot de passe requis "})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.MotDePasse), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "erreur de hachage"})
		return
	}
	u := Utilisateur{Nom: in.Nom, Email: in.Email, MotDePasse: string(hash), Role: "particulier"}
	if err := db.Create(&u).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"erreur": "cet email est déjà utilisé"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "compte créé"})
}

// clé du serveur , utilisée pour signer et verifier les token, pour l'instant je l'ai mise ici mais je devrais la mettre dans une variable d'envionnement
var cleSecrete []byte

type idenfiants struct {
	Email      string `json:"email"`
	MotDePasse string `json:"mot_de_passe"`
}

func login(c *gin.Context) {
	var creds idenfiants
	if err := c.ShouldBindJSON(&creds); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}
	var utilisateur Utilisateur
	//cherche le user par email. Le ? evite une injection SQL donc la valeru est sécurisé
	if err := db.Where("email =?", creds.Email).First(&utilisateur).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"erreur": "identifiants incorrects"})
		return
	}

	//compare le mot de passe envoyé avc celui qui est hashé
	if err := bcrypt.CompareHashAndPassword([]byte(utilisateur.MotDePasse), []byte(creds.MotDePasse)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"erreur": "identifiants incorrects"})
		return
	}

	if !utilisateur.Actif {
		c.JSON(http.StatusUnauthorized, gin.H{"erreur": "compte désactivé"})
		return
	}

	//creer un token contenant l'id, le role du user
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":   utilisateur.ID,
		"role": utilisateur.Role,
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
	})

	//signe le token avec la clé secrete poru que personne ne puisse le modif/supp
	tokenSigne, err := token.SignedString(cleSecrete)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "erreur lors de la génération du token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"token": tokenSigne,
		"role":  utilisateur.Role,
	})
}

func authAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		//récupère l'en tete ou le front doit envoyer le token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"erreur": "token manquant"})
			c.Abort()
			return
		}

		// enleve le mot bearer pour garder que le token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		//verification du token par rapport à la clé
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("signature invalide (algo)")
			}
			return cleSecrete, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"erreur": "token invalide"})
			c.Abort()
			return
		}

		claims := token.Claims.(jwt.MapClaims)
		id := claims["id"]
		var utilisateur Utilisateur
		if err := db.First(&utilisateur, id).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"erreur": "utilisateur introuvable"})
			c.Abort()
			return
		}
		if !utilisateur.Actif {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "compte désactivé"})
			c.Abort()
			return
		}

		//meme si le token est valide on veirfie que le token appartient bien à l'admin
		if utilisateur.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "accès réservé aux admins"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func authAdminOuSalarie() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"erreur": "token manquant"})
			c.Abort()
			return
		}

		// Enlève le mot Bearer pour garder uniquement le token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("signature invalide (algo)")
			}
			return cleSecrete, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"erreur": "token invalide"})
			c.Abort()
			return
		}

		claims := token.Claims.(jwt.MapClaims)
		id := claims["id"]
		var utilisateur Utilisateur
		if err := db.First(&utilisateur, id).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"erreur": "user introuvable"})
			c.Abort()
			return
		}
		if !utilisateur.Actif {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "compte désactivé"})
			c.Abort()
			return
		}
		// Vérifie que l'utilisateur est admin ou salarié
		if utilisateur.Role != "admin" && utilisateur.Role != "salarie" {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "accès réservé au personnel"})
			c.Abort()
			return
		}

		c.Set("userID", float64(utilisateur.ID))
		c.Set("role", utilisateur.Role)

		c.Next()
	}
}

func authConnecte() gin.HandlerFunc {
	return func(c *gin.Context) {
		//récupère l'en tete ou le front doit envoyer le token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"erreur": "token manquant"})
			c.Abort()
			return
		}

		// enleve le mot bearer pour garder que le token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		//verification du token par rapport à la clé
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("signature invalide (algo)")
			}
			return cleSecrete, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"erreur": "token invalide"})
			c.Abort()
			return
		}

		claims := token.Claims.(jwt.MapClaims)
		id := claims["id"]
		var utilisateur Utilisateur
		if err := db.First(&utilisateur, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erreur": " utilisateur introuvables"})
			c.Abort()
			return
		}

		if !utilisateur.Actif {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "compte désactivé"})
			c.Abort()
			return
		}

		c.Set("userID", float64(utilisateur.ID))
		c.Set("role", utilisateur.Role)

		c.Next()
	}
}
func authProfessionnel() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, existe := c.Get("role")
		if !existe || role != "professionnel" {
			c.JSON(http.StatusForbidden, gin.H{"erreur ": "accès réservé aux professionnels"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func getCategories(c *gin.Context) {
	var categoriePresta []CategoriePrestation
	db.Find(&categoriePresta)
	c.JSON(http.StatusOK, categoriePresta)
}

func creerCategorie(c *gin.Context) {
	var nouvel CategoriePrestation
	if err := c.ShouldBindJSON(&nouvel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": " données incorrectes"})
		return
	}
	if err := db.Create(&nouvel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}
	c.JSON(http.StatusCreated, nouvel)
}

func modifierCategorie(c *gin.Context) {
	id := c.Param("id")
	var categoriePresta CategoriePrestation
	if err := db.First(&categoriePresta, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "catégories introuvables"})
		return
	}

	if err := c.ShouldBindJSON(&categoriePresta); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données invalides"})
		return
	}
	db.Save(&categoriePresta)
	c.JSON(http.StatusOK, categoriePresta)
}

func supprimerCategorie(c *gin.Context) {
	id := c.Param("id")
	if err := db.Delete(&CategoriePrestation{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "suppression impossible"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "catégorie supprimée"})
}

func getCatalogue(c *gin.Context) {
	var annonces []Annonce
	db.Where("statut = ?", "VALIDE").Find(&annonces)
	c.JSON(http.StatusOK, annonces)
}

func getPrestation(c *gin.Context) {
	var prestation []Prestation
	db.Find(&prestation)
	c.JSON(http.StatusOK, prestation)
}

func creerPrestation(c *gin.Context) {
	var nouvel Prestation
	if err := c.ShouldBindJSON(&nouvel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": " données incorrectes"})
		return
	}
	if err := db.Create(&nouvel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}
	c.JSON(http.StatusCreated, nouvel)
}

func modifierPrestation(c *gin.Context) {
	id := c.Param("id")
	var prestation Prestation
	if err := db.First(&prestation, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "prestations introuvables"})
		return
	}
	if err := c.ShouldBindJSON(&prestation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données invalides"})
		return
	}
	db.Save(&prestation)
	c.JSON(http.StatusOK, prestation)
}

func supprimerPrestation(c *gin.Context) {
	id := c.Param("id")
	if err := db.Delete(&Prestation{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "suppression impossible"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "prestation supprimée"})
}

func getEvenement(c *gin.Context) {
	var evenement []Evenement
	db.Find(&evenement)
	c.JSON(http.StatusOK, evenement)
}

func getPlacesEvenement(c *gin.Context) {
	id := c.Param("id")
	var nombre int64
	db.Model(&Inscription{}).Where("evenement_id = ?", id).Count(&nombre)
	c.JSON(http.StatusOK, gin.H{"inscrits": nombre})
}

func creerEvenement(c *gin.Context) {
	var nouvel Evenement

	if err := c.ShouldBindJSON(&nouvel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}

	// Vérifier que la formation existe
	var formation Formation
	if err := db.First(&formation, nouvel.FormationID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"erreur":            "formation introuvable",
			"formation_id_recu": nouvel.FormationID,
		})
		return
	}
	if formation.Statut != "VALIDEE" {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "formation non validée"})
		return
	}

	nouvel.Titre = formation.Nom
	nouvel.Description = formation.Description
	nouvel.Tarif = formation.Tarif

	var deja Evenement
	if err := db.Where("formation_id = ?", nouvel.FormationID).First(&deja).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"erreur": "cette formation a déjà un évènements"})
		return
	}

	if err := db.Create(&nouvel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}

	c.JSON(http.StatusCreated, nouvel)
}

func getToutesFormations(c *gin.Context) {
	var formations []Formation
	db.Find(&formations)
	c.JSON(http.StatusOK, formations)
}

func getMesFormations(c *gin.Context) {
	userID, _ := c.Get("userID")
	var formations []Formation
	db.Where("utilisateur_id = ?", uint(userID.(float64))).Find(&formations)
	c.JSON(http.StatusOK, formations)
}

func modifierEvenement(c *gin.Context) {
	id := c.Param("id")
	var evenement Evenement

	if err := db.First(&evenement, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "événement introuvable"})
		return
	}

	if err := c.ShouldBindJSON(&evenement); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données invalides"})
		return
	}

	if err := db.Save(&evenement).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "modification impossible"})
		return
	}

	c.JSON(http.StatusOK, evenement)
}

func supprimerEvenement(c *gin.Context) {
	id := c.Param("id")
	if err := db.Delete(&Evenement{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "suppression impossible"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "évènements supprimée"})
}

func getAnnonce(c *gin.Context) {
	var annonce []Annonce
	db.Find(&annonce)
	c.JSON(http.StatusOK, annonce)
}

func creerAnnonce(c *gin.Context) {
	var nouvel Annonce
	if err := c.ShouldBindJSON(&nouvel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": " données incorrectes"})
		return
	}

	userID, _ := c.Get("userID")
	nouvel.UtilisateurID = uint(userID.(float64))
	nouvel.DatePublication = time.Now().Format("2006-01-02")
	nouvel.ID = 0
	nouvel.Statut = "EN_ATTENTE"
	if err := db.Create(&nouvel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}

	fmt.Println("nature enregsitre", nouvel.NatureAnnonce)
	c.JSON(http.StatusCreated, nouvel)
}

type ModifierAnnonceInput struct {
	Titre         string  `json:"titre"`
	Description   string  `json:"description"`
	TypeAnnonce   string  `json:"type_annonce"`
	PrixVente     float64 `json:"prix_vente"`
	NatureAnnonce string  `json:"nature_annonce"`
}

func modifierAnnonce(c *gin.Context) {
	id := c.Param("id")
	var annonce Annonce
	if err := db.First(&annonce, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "Annonces introuvables"})
		return
	}
	var input ModifierAnnonceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données invalides"})
		return
	}

	userID, _ := c.Get("userID")
	role, _ := c.Get("role")
	if role != "admin" && uint(userID.(float64)) != annonce.UtilisateurID {
		c.JSON(http.StatusForbidden, gin.H{"erreur": " vous ne pouvez pas modifier cette annonce"})
		return
	}

	annonce.Description = input.Description
	annonce.TypeAnnonce = input.TypeAnnonce
	annonce.PrixVente = input.PrixVente
	annonce.Titre = input.Titre
	annonce.PrixVente = input.PrixVente
	annonce.NatureAnnonce = input.NatureAnnonce
	annonce.Statut = "EN_ATTENTE"

	if input.NatureAnnonce == "DON" {
		annonce.PrixVente = 0
	}

	if err := db.Save(&annonce).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "erreur lors de la modification"})
		return
	}
	c.JSON(http.StatusOK, annonce)
}

func supprimerAnnonce(c *gin.Context) {
	userID, _ := c.Get("userID")
	role, _ := c.Get("role")
	id := c.Param("id")

	var annonce Annonce
	if err := db.First(&annonce, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "annonce introuvable"})
		return
	}

	if role != "admin" && annonce.UtilisateurID != uint(userID.(float64)) {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "vous ne pouvez supprimer que vos propres annonces"})
		return
	}

	if err := db.Delete(&Annonce{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "suppression impossible"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "annonce supprimée"})
}

func changerStatutAnnonces(c *gin.Context) {
	id := c.Param("id")

	var annonce Annonce
	if err := db.First(&annonce, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "annonces introuvables"})
		return
	}
	var input struct {
		Statut string `json:"statut"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données invalides"})
		return
	}

	if input.Statut != "VALIDE" && input.Statut != "REFUSE" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "statut invalide"})
		return
	}

	annonce.Statut = input.Statut

	if err := db.Save(&annonce).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "erreur lors du changement de statut"})
		return
	}
	c.JSON(http.StatusOK, annonce)
}

func getMesAnnonces(c *gin.Context) {
	userID, _ := c.Get("userID")

	var annonces []Annonce
	db.Where("utilisateur_id = ?", uint(userID.(float64))).Find(&annonces)

	c.JSON(http.StatusOK, annonces)
}

func getProfile(c *gin.Context) {
	userID, _ := c.Get("userID")
	var utilisateur Utilisateur
	db.First(&utilisateur, uint(userID.(float64)))
	utilisateur.MotDePasse = ""
	c.JSON(http.StatusOK, utilisateur)
}

type ProfilInput struct {
	Nom        string `json:"nom"`
	Email      string `json:"email"`
	MotDePasse string `json:"mot_de_passe"`
}

func modifierProfil(c *gin.Context) {
	userID, _ := c.Get("userID")
	var utilisateur Utilisateur
	if err := db.First(&utilisateur, uint(userID.(float64))).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "utilisateur introuvable"})
		return
	}

	var in ProfilInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données invalides"})
		return
	}

	if in.Nom != "" {
		utilisateur.Nom = in.Nom
	}
	if in.Email != "" {
		utilisateur.Email = in.Email
	}
	if in.MotDePasse != "" {
		if len(in.MotDePasse) < 8 {
			c.JSON(http.StatusBadRequest, gin.H{"erreur": "mot de passe trop court"})
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(in.MotDePasse), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"erreur": "erreur de hachage"})
			return
		}
		utilisateur.MotDePasse = string(hash)
	}

	if err := db.Save(&utilisateur).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"erreur": "email déjà utilisé"})
		return
	}
	utilisateur.MotDePasse = ""
	c.JSON(http.StatusOK, utilisateur)
}

func getScore(c *gin.Context) {
	userID, _ := c.Get("userID")
	var nombre int64
	db.Model(&Annonce{}).Where("utilisateur_id = ?", uint(userID.(float64))).Count(&nombre)

	score := nombre * 10
	c.JSON(http.StatusOK, gin.H{"score": score})

}

func getConseils(c *gin.Context) {
	var conseil []Conseil
	db.Find(&conseil)
	c.JSON(http.StatusOK, conseil)
}

func creerConseil(c *gin.Context) {
	var nouvel Conseil
	if err := c.ShouldBindJSON(&nouvel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": " données incorrectes"})
		return
	}
	if err := db.Create(&nouvel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}
	c.JSON(http.StatusCreated, nouvel)
}

func supprimerConseil(c *gin.Context) {
	id := c.Param("id")
	if err := db.Delete(&Conseil{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "suppression impossible"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "évènements supprimée"})
}
func modifierConseil(c *gin.Context) {
	id := c.Param("id")
	var conseil Conseil
	if err := db.First(&conseil, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "conseil introuvable"})
		return
	}

	var input struct {
		Titre   string `json:"titre"`
		Contenu string `json:"contenu"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données invalides"})
		return
	}

	conseil.Titre = input.Titre
	conseil.Contenu = input.Contenu

	if err := db.Save(&conseil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "erreur lors de la modification"})
		return
	}
	c.JSON(http.StatusOK, conseil)
}

func getActualites(c *gin.Context) {
	var actualites []Actualite
	db.Find(&actualites)
	c.JSON(http.StatusOK, actualites)
}

func creerActualite(c *gin.Context) {
	var nouvel Actualite
	if err := c.ShouldBindJSON(&nouvel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": " données incorrectes"})
		return
	}
	if err := db.Create(&nouvel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}
	c.JSON(http.StatusCreated, nouvel)
}

func supprimerActualite(c *gin.Context) {
	id := c.Param("id")
	if err := db.Delete(&Actualite{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "suppression impossible"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "actualité supprimée"})
}
func modifierActualite(c *gin.Context) {
	id := c.Param("id")
	var actualite Actualite
	if err := db.First(&actualite, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "actualité introuvable"})
		return
	}

	var input struct {
		Titre   string `json:"titre"`
		Contenu string `json:"contenu"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données invalides"})
		return
	}

	actualite.Titre = input.Titre
	actualite.Contenu = input.Contenu

	if err := db.Save(&actualite).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "erreur lors de la modification"})
		return
	}
	c.JSON(http.StatusOK, actualite)
}

func sInscrire(c *gin.Context) {
	userID, _ := c.Get("userID")

	var inscription Inscription
	if err := c.ShouldBindJSON(&inscription); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}

	inscription.UtilisateurID = uint(userID.(float64))
	var existante Inscription
	erreur := db.Where("utilisateur_id = ? AND evenement_id = ?", inscription.UtilisateurID, inscription.EvenementID).First(&existante).Error
	if erreur == nil {
		c.JSON(http.StatusConflict, gin.H{"erreur": "vous êtes déjà inscrit à cet événement"})
		return
	}
	var evenement Evenement
	if err := db.First(&evenement, inscription.EvenementID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "événement introuvable"})
		return
	}
	if evenement.Tarif > 0 {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "cet évnement est payant"})
		return
	}
	var nb int64
	db.Model(&Inscription{}).Where("evenement_id = ?", inscription.EvenementID).Count(&nb)
	if int(nb) >= evenement.CapaciteMax {
		c.JSON(http.StatusConflict, gin.H{"erreur": "événement complet"})
		return
	}
	inscription.ID = 0

	if err := db.Create(&inscription).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "inscription impossible"})
		return
	}
	c.JSON(http.StatusCreated, inscription)
}

func getMesInscriptions(c *gin.Context) {
	userID, _ := c.Get("userID")

	var inscriptions []Inscription
	db.Where("utilisateur_id = ?", uint(userID.(float64))).Find(&inscriptions)

	var evenementIDs []uint
	for _, i := range inscriptions {
		evenementIDs = append(evenementIDs, i.EvenementID)
	}

	var evenements []Evenement
	db.Where("id IN ?", evenementIDs).Find(&evenements)

	c.JSON(http.StatusOK, evenements)
}

func getConteneur(c *gin.Context) {
	var conteneur []DepotConteneur
	db.Omit("code_ouverture", "code_barres").Find(&conteneur)
	c.JSON(http.StatusOK, conteneur)
}

func getmesConteneur(c *gin.Context) {
	userID, _ := c.Get("userID")

	var conteneur []DepotConteneur
	db.Where("utilisateur_id = ?", uint(userID.(float64))).Find(&conteneur)

	c.JSON(http.StatusOK, conteneur)
}

func creerConteneur(c *gin.Context) {
	var nouvel DepotConteneur
	if err := c.ShouldBindJSON(&nouvel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}

	userID, _ := c.Get("userID")
	nouvel.ID = 0
	nouvel.UtilisateurID = uint(userID.(float64))
	nouvel.Statut = "EN_ATTENTE"

	var annonce Annonce
	if err := db.First(&annonce, nouvel.AnnonceID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "annonce introuvable"})
		return
	}
	if annonce.UtilisateurID != nouvel.UtilisateurID || annonce.Statut != "VALIDE" {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "annonce non valide ou qui ne vous appartient pas"})
		return
	}
	nouvel.Titre = annonce.Titre
	nouvel.Description = annonce.Description

	if err := db.Create(&nouvel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}
	c.JSON(http.StatusCreated, nouvel)
}

func modifierConteneur(c *gin.Context) {
	id := c.Param("id")

	var conteneur DepotConteneur
	if err := db.First(&conteneur, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "Conteneur introuvable"})
		return
	}

	var input struct {
		Statut string `json:"statut"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "Données invalides"})
		return
	}

	if conteneur.Statut != "EN_ATTENTE" {
		c.JSON(http.StatusConflict, gin.H{"erreur": "Cette demande a déjà été traitée"})
		return
	}

	if input.Statut != "VALIDE" && input.Statut != "REFUSE" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "Statut invalide"})
		return
	}

	conteneur.Statut = input.Statut

	if input.Statut == "VALIDE" {
		conteneur.CodeOuverture = fmt.Sprintf("%d", rand.Intn(900000)+100000)
		conteneur.CodeBarres = fmt.Sprintf("CONT-%06d", conteneur.ID)
	}

	if input.Statut == "REFUSE" {
		conteneur.CodeOuverture = ""
		conteneur.CodeBarres = ""
	}

	if err := db.Save(&conteneur).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "Erreur lors du traitement"})
		return
	}

	c.JSON(http.StatusOK, conteneur)
}

func supprimerConteneur(c *gin.Context) {
	userID, _ := c.Get("userID")
	role, _ := c.Get("role")
	id := c.Param("id")

	var conteneur DepotConteneur
	if err := db.First(&conteneur, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "conteneur introuvable"})
		return
	}

	if role != "admin" && conteneur.UtilisateurID != uint(userID.(float64)) {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "vous ne pouvez supprimer que vos propres conteneurs"})
		return
	}

	if err := db.Delete(&DepotConteneur{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "suppression impossible"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "conteneur supprimée"})
}

func genererPDFConteneur(c *gin.Context) {
	id := c.Param("id")
	var conteneur DepotConteneur
	if err := db.First(&conteneur, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "conteneur introuvable"})
		return
	}

	userID, _ := c.Get("userID")
	role, _ := c.Get("role")
	if role != "admin" && conteneur.UtilisateurID != uint(userID.(float64)) {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "accès refusé"})
		return
	}
	if conteneur.Statut != "VALIDE" {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "dépôt non validé"})
		return
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "Justificatif de depot - UpcycleConnect")
	pdf.Ln(20)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, "Titre : "+conteneur.Titre)
	pdf.Ln(10)
	pdf.Cell(40, 10, "Description : "+conteneur.Description)
	pdf.Ln(10)
	pdf.Cell(40, 10, "Statut : "+conteneur.Statut)
	pdf.Ln(10)
	pdf.Cell(40, 10, "Code d'ouverture : "+conteneur.CodeOuverture)
	pdf.Ln(10)
	pdf.Cell(40, 10, "Code-barres : "+conteneur.CodeBarres)

	c.Header("Content-Type", "application/pdf")
	pdf.Output(c.Writer)
}

func getConteneurARecuperer(c *gin.Context) {
	var depots []DepotConteneur
	db.Where("statut = ?", "VALIDE").Find(&depots)
	//on cache le code d'ouverture, le pro le recoit seulement si sa demande est acceptée
	for i := range depots {
		depots[i].CodeOuverture = ""
	}
	c.JSON(http.StatusOK, depots)
}

func creerDemandesRecuperation(c *gin.Context) {
	var input struct {
		ConteneurID uint `json:"conteneur_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": " données incorrectes"})
		return
	}

	fmt.Println("conteneur reçu :", input.ConteneurID)

	userID, _ := c.Get("userID")

	var conteneur DepotConteneur

	if err := db.First(&conteneur, input.ConteneurID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "conteneur introuvable"})
		return
	}

	if conteneur.Statut != "VALIDE" {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "conteneur indisponnible"})
		return
	}

	var existante DemandeRecuperation
	erreur := db.Where("conteneur_id = ? AND professionnel_id = ? AND statut = ? ", conteneur.ID, uint(userID.(float64)), "EN_ATTENTE").First(&existante).Error
	if erreur == nil {
		c.JSON(http.StatusConflict, gin.H{"erreur": "vous avez deja une demande en attente"})
		return
	}

	demande := DemandeRecuperation{
		ConteneurID:     conteneur.ID,
		ProfessionnelID: uint(userID.(float64)),
		ParticulierID:   conteneur.UtilisateurID,
		Statut:          "EN_ATTENTE",
	}
	if err := db.Create(&demande).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}

	c.JSON(http.StatusCreated, demande)
}

func getMesDemandesRecuperation(c *gin.Context) {
	userID, _ := c.Get("userID")

	var demandes []DemandeRecuperation
	db.Where("particulier_id = ?", uint(userID.(float64))).Find(&demandes)

	c.JSON(http.StatusOK, demandes)
}

func repondreDemandeRecuperation(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	var demande DemandeRecuperation
	if err := db.First(&demande, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "demande introuvable"})
		return
	}

	//seul le particulier qui a deposé le conteneur peut repondre
	if demande.ParticulierID != uint(userID.(float64)) {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "cette demande ne vous concerne pas"})
		return
	}

	if demande.Statut != "EN_ATTENTE" {
		c.JSON(http.StatusConflict, gin.H{"erreur": "cette demande a déjà été traitée"})
		return
	}

	var input struct {
		Statut string `json:"statut"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données invalides"})
		return
	}
	if input.Statut != "ACCEPTEE" && input.Statut != "REFUSEE" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "statut invalide"})
		return
	}

	demande.Statut = input.Statut
	if err := db.Save(&demande).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "erreur lors du traitement"})
		return
	}

	//si on accepte, le conteneur est reservé : il disparait de la liste des pros
	if input.Statut == "ACCEPTEE" {
		db.Model(&DepotConteneur{}).Where("id = ?", demande.ConteneurID).Update("statut", "RESERVE")
	}

	c.JSON(http.StatusOK, demande)
}

func afficherCodeBarres(c *gin.Context) {
	id := c.Param("id")

	var conteneur DepotConteneur
	if err := db.First(&conteneur, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "conteneur introuvable"})
		return
	}

	if conteneur.Statut != "VALIDE" {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "conteneur non validé"})
		return
	}
	userIDvaleur, _ := c.Get("userID")
	userID := uint(userIDvaleur.(float64))
	if conteneur.UtilisateurID != userID {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "ce conteneur ne vous appartient pas "})
		return
	}

	code, err := code128.Encode(conteneur.CodeBarres)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "génération du code-barres impossible"})
		return
	}

	codeRedimensionne, err := barcode.Scale(code, 400, 120)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "redimensionnement impossible"})
		return
	}

	c.Header("Content-Type", "image/png")

	if err := png.Encode(c.Writer, codeRedimensionne); err != nil {
		return
	}
}

func getMesDemandesPro(c *gin.Context) {
	userID, _ := c.Get("userID")

	var demandes []DemandeRecuperation
	db.Where("professionnel_id = ?", uint(userID.(float64))).Find(&demandes)

	//liste vide et pas nil, sinon le front recoit null
	resultat := []gin.H{}
	for _, d := range demandes {
		var conteneur DepotConteneur
		db.First(&conteneur, d.ConteneurID)

		//le code d'ouverture est donné seulement si le particulier a accepté
		code := ""
		if d.Statut == "ACCEPTEE" {
			code = conteneur.CodeOuverture
		}

		resultat = append(resultat, gin.H{
			"ID":             d.ID,
			"statut":         d.Statut,
			"titre":          conteneur.Titre,
			"code_ouverture": code,
		})
	}
	c.JSON(http.StatusOK, resultat)
}

func confirmerRecuperation(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	var demande DemandeRecuperation
	if err := db.First(&demande, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "demande introuvable"})
		return
	}
	if demande.ProfessionnelID != uint(userID.(float64)) {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "cette demande ne vous appartient pas"})
		return
	}
	if demande.Statut != "ACCEPTEE" {
		c.JSON(http.StatusConflict, gin.H{"erreur": "la demande n'a pas été acceptée"})
		return
	}

	var input struct {
		CodeBarres string `json:"code_barres"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données invalides"})
		return
	}

	var conteneur DepotConteneur
	db.First(&conteneur, demande.ConteneurID)
	if conteneur.Statut != "VALIDE" {
		c.JSON(http.StatusConflict, gin.H{"erreur": " depot pas validé par l'admin "})
		return
	}

	//on verifie que le code scanné est bien celui de l'objet
	if input.CodeBarres != conteneur.CodeBarres {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "ce code-barres ne correspond pas à l'objet"})
		return
	}

	demande.Statut = "TERMINEE"
	db.Save(&demande)
	conteneur.Statut = "RECUPERE"
	db.Save(&conteneur)

	c.JSON(http.StatusOK, demande)
}

func getDemandesRecuperation(c *gin.Context) {
	var demandes []DemandeRecuperation
	db.Find(&demandes)
	c.JSON(http.StatusOK, demandes)
}

func creerFormation(c *gin.Context) {
	var formation Formation
	if err := c.ShouldBindJSON(&formation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}

	formation.Statut = "EN_ATTENTE"
	userID, _ := c.Get("userID")
	formation.UtilisateurID = uint(userID.(float64))
	formation.ID = 0

	if err := db.Create(&formation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}

	c.JSON(http.StatusCreated, formation)

}

func getFormations(c *gin.Context) {
	var formation []Formation
	if err := db.Where("statut = ?", "VALIDEE").Find(&formation).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "récupérations impossible"})
		return
	}
	c.JSON(http.StatusOK, formation)
}

func validerFormation(c *gin.Context) {
	id := c.Param("id")
	var formation Formation
	if err := db.First(&formation, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "formation introuvabke"})
		return
	}

	var demande struct {
		Statut string `json:"statut"`
	}

	if err := c.ShouldBindJSON(&demande); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}

	if demande.Statut != "VALIDEE" && demande.Statut != "REFUSEE" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "statut invalide"})
		return

	}

	formation.Statut = demande.Statut

	if err := db.Save(&formation).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "validation impossible"})
		return
	}
	c.JSON(http.StatusOK, formation)

}

func creerDemandeAnnonce(c *gin.Context) {
	var demande DemandeAnnonce

	if err := c.ShouldBindJSON(&demande); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données invalides"})
		return
	}

	userID, _ := c.Get("userID")
	professionnelID := uint(userID.(float64))

	var annonce Annonce
	if err := db.First(&annonce, demande.AnnonceID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "annonce introuvable"})
		return
	}

	if annonce.UtilisateurID == professionnelID {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "vous ne pouvez pas demander votre propre annonce"})
		return
	}

	if annonce.Statut != "VALIDE" {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "annonce indisponible"})
		return
	}

	var existante DemandeAnnonce
	if err := db.Where("annonce_id = ? AND professionnel_id = ? AND statut = ?", demande.AnnonceID, professionnelID, "EN_ATTENTE").First(&existante).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"erreur": "vous avez déjà une demande en attente"})
		return
	}

	nouvelleDemande := DemandeAnnonce{
		AnnonceID:       annonce.ID,
		ProfessionnelID: professionnelID,
		ParticulierID:   annonce.UtilisateurID,
		Statut:          "EN_ATTENTE",
	}

	if err := db.Create(&nouvelleDemande).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "impossible de créer la demande"})
		return
	}

	c.JSON(http.StatusCreated, nouvelleDemande)
}

func getMesDemandesAnnonces(c *gin.Context) {
	userID, _ := c.Get("userID")
	particulierID := uint(userID.(float64))

	var demandes []DemandeAnnonce

	if err := db.Where("particulier_id = ?", particulierID).Order("created_at DESC").Find(&demandes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "impossible de recuperer  les demande"})
		return
	}
	c.JSON(http.StatusOK, demandes)

}

func repondreDemandeAnnonce(c *gin.Context) {
	id := c.Param("id")

	var demande DemandeAnnonce
	if err := db.First(&demande, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "Demande introuvable"})
		return
	}

	userID, _ := c.Get("userID")
	particulierID := uint(userID.(float64))

	if demande.ParticulierID != particulierID {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "Vous ne pouvez pas répondre à cette demande"})
		return
	}

	if demande.Statut != "EN_ATTENTE" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "Cette demande a déjà été traitée"})
		return
	}

	var reponse struct {
		Statut string `json:"statut"`
	}

	if err := c.ShouldBindJSON(&reponse); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "Réponse invalide"})
		return
	}

	if reponse.Statut != "ACCEPTEE" && reponse.Statut != "REFUSEE" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "Statut invalide"})
		return
	}
	var annonce Annonce
	if err := db.First(&annonce, demande.AnnonceID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "annonce introuvable"})
		return
	}

	if reponse.Statut == "ACCEPTEE" && annonce.Statut != "VALIDE" {
		c.JSON(http.StatusConflict, gin.H{"erreur": "cette annonce n'est plus disponible"})
		return
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		demande.Statut = reponse.Statut
		if err := tx.Save(&demande).Error; err != nil {
			return err
		}
		if reponse.Statut != "ACCEPTEE" {
			return nil
		}

		// l'annonce disparaît du catalogue
		if err := tx.Model(&annonce).Update("statut", "RESERVEE").Error; err != nil {
			return err
		}

		// les autres pros sont refusés automatiquement
		if err := tx.Model(&DemandeAnnonce{}).
			Where("annonce_id = ? AND id <> ? AND statut = ?", demande.AnnonceID, demande.ID, "EN_ATTENTE").
			Update("statut", "REFUSEE").Error; err != nil {
			return err
		}

		// dépôt en attente de validation par l'admin
		depot := DepotConteneur{
			Titre:           annonce.Titre,
			Description:     annonce.Description,
			Statut:          "EN_ATTENTE",
			UtilisateurID:   particulierID,
			AnnonceID:       annonce.ID,
			ProfessionnelID: demande.ProfessionnelID,
		}
		if err := tx.Create(&depot).Error; err != nil {
			return err
		}

		// demande de récupération du pro (utilisée pour le scan)
		recup := DemandeRecuperation{
			ConteneurID:     depot.ID,
			ProfessionnelID: demande.ProfessionnelID,
			ParticulierID:   particulierID,
			Statut:          "ACCEPTEE",
		}
		return tx.Create(&recup).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "Impossible d'enregistrer la réponse"})
		return
	}

	c.JSON(http.StatusOK, demande)
}

func getMesDemandesAnnoncesPro(c *gin.Context) {
	userID, _ := c.Get("userID")
	professionnelID := uint(userID.(float64))

	var demandes []DemandeAnnonce
	if err := db.Where("professionnel_id = ?", professionnelID).Order("created_at DESC").Find(&demandes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "Impossible de récupérer vos demandes"})
		return
	}

	resultat := []gin.H{}
	for _, d := range demandes {
		var annonce Annonce
		db.First(&annonce, d.AnnonceID)

		//le pro a deja paye ?
		paye := false
		var transaction Transaction
		if err := db.Where("type_achat = ? AND element_id = ? AND utilisateur_id = ? AND statut = ?", "ANNONCE", d.AnnonceID, professionnelID, "REUSSI").First(&transaction).Error; err == nil {
			paye = true
		}

		commission := math.Round(annonce.PrixVente*0.10*100) / 100

		resultat = append(resultat, gin.H{
			"ID":             d.ID,
			"annonce_id":     d.AnnonceID,
			"statut":         d.Statut,
			"titre":          annonce.Titre,
			"nature_annonce": annonce.NatureAnnonce,
			"prix_vente":     annonce.PrixVente,
			"commission":     commission,
			"total":          math.Round((annonce.PrixVente+commission)*100) / 100,
			"paye":           paye,
		})
	}
	c.JSON(http.StatusOK, resultat)
}

func getDemandesAnnoncesAdmin(c *gin.Context) {
	var demandes []DemandeAnnonce
	db.Order("created_at DESC").Find(&demandes)
	c.JSON(http.StatusOK, demandes)

}

func creerReservation(c *gin.Context) {
	userID, _ := c.Get("userID")

	var reservation Reservation
	if err := c.ShouldBindJSON(&reservation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}

	var prestation Prestation
	if err := db.First(&prestation, reservation.PrestationID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "prestation introuvable"})
		return
	}

	if prestation.Tarif > 0 {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "cette prestation est payante"})
		return
	}
	reservation.ID = 0
	reservation.UtilisateurID = uint(userID.(float64))
	if err := db.Create(&reservation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "reservation impossible"})
		return
	}
	c.JSON(http.StatusCreated, reservation)
}

func getMesReservations(c *gin.Context) {
	userID, _ := c.Get("userID")
	var reservations []Reservation
	db.Where("utilisateur_id = ? ", uint(userID.(float64))).Find(&reservations)
	c.JSON(http.StatusOK, reservations)
}

func getMesFactures(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := uint(userID.(float64))

	var factures []Facture
	db.Where("acheteur_id = ? OR vendeur_id = ? ", id, id).Find(&factures)

	c.JSON(http.StatusOK, factures)
}

func telechargerFacture(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")
	role, _ := c.Get("role")

	var facture Facture
	if err := db.First(&facture, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "facture introuvable"})
		return
	}

	moi := uint(userID.(float64))
	if role != "admin" && facture.AcheteurID != moi && facture.VendeurID != moi {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "accès refusé"})
		return
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "Facture - UpcycleConnect")
	pdf.Ln(20)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, fmt.Sprintf("Facture no %d", facture.ID))
	pdf.Ln(10)
	pdf.Cell(40, 10, "Date : "+facture.CreatedAt.Format("02/01/2006"))
	pdf.Ln(10)
	pdf.Cell(40, 10, "Description : "+facture.Description)
	pdf.Ln(10)
	pdf.Cell(40, 10, fmt.Sprintf("Montant : %.2f EUR", facture.Montant))

	c.Header("Content-Type", "application/pdf")
	pdf.Output(c.Writer)
}

func getTousLesSujets(c *gin.Context) {
	sujets := []SujetForum{}
	if err := db.Order("created_at DESC").Find(&sujets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "impossible de recuperer les sujets"})
		return
	}
	c.JSON(http.StatusOK, sujets)

}

func creerSujet(c *gin.Context) {
	var input struct {
		Titre   string `json:"titre"`
		Contenu string `json:"contenu"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}
	if input.Titre == "" || input.Contenu == "" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "titre et contenu requis"})
		return
	}

	// l'auteur vient de l'utilisateur connecté, jamais du JSON
	userID, _ := c.Get("userID")
	var utilisateur Utilisateur
	if err := db.First(&utilisateur, uint(userID.(float64))).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "utilisateur introuvable"})
		return
	}

	nouvel := SujetForum{
		Titre:     input.Titre,
		Contenu:   input.Contenu,
		AuteurID:  utilisateur.ID,
		AuteurNom: utilisateur.Nom,
	}
	if err := db.Create(&nouvel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}
	c.JSON(http.StatusCreated, nouvel)
}

func SujetMessage(c *gin.Context) {
	messages := []MessageForum{}
	if err := db.Where("sujet_id = ?", c.Param(("id"))).Order("created_at ASC").Find(&messages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "impossible de recuperer les messages"})
		return
	}
	c.JSON(http.StatusOK, messages)

}

func repondreMessage(c *gin.Context) {
	var input struct {
		Contenu string `json:"contenu"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}
	if input.Contenu == "" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "contenu requis"})
		return
	}

	var sujet SujetForum
	if err := db.First(&sujet, "id = ?", c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "sujet introuvable"})
		return
	}

	// l'auteur vient de l'utilisateur connecté, jamais du JSON
	userID, _ := c.Get("userID")
	var utilisateur Utilisateur
	if err := db.First(&utilisateur, uint(userID.(float64))).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "utilisateur introuvable"})
		return
	}

	nouvel := MessageForum{
		Contenu:   input.Contenu,
		AuteurID:  utilisateur.ID,
		AuteurNom: utilisateur.Nom,
		SujetID:   sujet.ID,
	}
	if err := db.Create(&nouvel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}
	c.JSON(http.StatusCreated, nouvel)
}

func modererforum(c *gin.Context) {
	var message MessageForum
	if err := db.First(&message, "id = ?", c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "message introuvable"})
		return
	}

	if err := db.Delete(&message).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "suppression impossible"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "messages supprimée"})

}

func getImpact(c *gin.Context) {

	var poids = map[string]float64{
		"Mobilier":     15,
		"Vêtements":    1,
		"Électronique": 3,
		"Décoration":   2,
	}

	var co2 = map[string]float64{
		"Mobilier":     1.5,
		"Vêtements":    10,
		"Électronique": 20,
		"Décoration":   2,
	}

	userID, _ := c.Get("userID")
	var conteneurs []DepotConteneur
	if err := db.Where("utilisateur_id = ? AND statut = ?", uint(userID.(float64)), "RECUPERE").Find(&conteneurs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "impossible de calculer l'impact"})
		return
	}
	totalKG := 0.0
	totalCO2 := 0.0

	for _, d := range conteneurs {
		var annonce Annonce
		db.First(&annonce, d.AnnonceID)
		kg := poids[annonce.TypeAnnonce]
		totalKG += kg
		totalCO2 += kg * co2[annonce.TypeAnnonce]
	}

	c.JSON(http.StatusOK, gin.H{"dechets_evites_kg": totalKG, "co2_evite_kg": totalCO2})

}

func tutorielVU(c *gin.Context) {
	userID, _ := c.Get("userID")
	if err := db.Model(&Utilisateur{}).Where("id = ?", uint(userID.(float64))).Update("tutoriel_vu", true).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "mise à jour impossible"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "tutoriel terminé"})
}

func getLangues(c *gin.Context) {
	fichiers, err := filepath.Glob("static/??.json")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "lecture des langues impossible"})
		return
	}
	langues := []string{}
	for _, f := range fichiers {
		langues = append(langues, strings.TrimSuffix(filepath.Base(f), ".json"))
	}
	c.JSON(http.StatusOK, langues)
}

type input struct {
	UtilisateurID string `json:"utilisateur_id"`
	Role          string `json:"role"`
	Titre         string `json:"titre"`
	Message       string `json:"message"`
}

type NotificationInput struct {
	UtilisateurID uint   `json:"utilisateur_id"`
	Role          string `json:"role"`
	Titre         string `json:"titre"`
	Message       string `json:"message"`
}

func envoyerNotification(c *gin.Context) {
	var in NotificationInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}
	if in.Titre == "" || in.Message == "" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "titre et message requis"})
		return
	}
	if in.UtilisateurID == 0 && in.Role == "" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "destinataire requis (utilisateur ou rôle)"})
		return
	}

	// cas 1 : un seul utilisateur
	if in.UtilisateurID != 0 {
		var utilisateur Utilisateur
		if err := db.First(&utilisateur, "id = ?", in.UtilisateurID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erreur": "utilisateur introuvable"})
			return
		}
		n := Notification{UtilisateurID: utilisateur.ID, Titre: in.Titre, Message: in.Message}
		if err := db.Create(&n).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"envoyees": 1})
		return
	}

	// cas 2 : tous les utilisateurs d'un rôle
	var destinataires []Utilisateur
	if err := db.Where("role = ?", in.Role).Find(&destinataires).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "recherche impossible"})
		return
	}
	if len(destinataires) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "aucun utilisateur pour ce rôle"})
		return
	}

	envoyees := 0
	for _, u := range destinataires {
		n := Notification{UtilisateurID: u.ID, Titre: in.Titre, Message: in.Message}
		if err := db.Create(&n).Error; err == nil {
			envoyees++
		}
	}
	c.JSON(http.StatusCreated, gin.H{"envoyees": envoyees})
}

func getMesNotifications(c *gin.Context) {
	userID, _ := c.Get("userID")

	liste := []Notification{}
	if err := db.Where("utilisateur_id = ?", uint(userID.(float64))).Order("created_at DESC").Find(&liste).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "Impossible de récupérer vos notifications"})
		return
	}
	c.JSON(http.StatusOK, liste)
}

func marquerNotificationLue(c *gin.Context) {
	id := c.Param("id")

	userID, _ := c.Get("userID")

	var notification Notification
	if err := db.First(&notification, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "notification introuvable"})
		return
	}

	// une notification ne peut être marquée lue que par son destinataire
	if notification.UtilisateurID != uint(userID.(float64)) {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "cette notification ne vous appartient pas"})
		return
	}

	if err := db.Model(&notification).Update("lue", true).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "mise à jour impossible"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "notification lue"})
}

type ProjetInput struct {
	Titre       string  `json:"titre"`
	Description string  `json:"description"`
	Avancement  float64 `json:"avancement"`
	MisEnAvant  bool    `json:"mis_en_avant"`
}

func getMesProjets(c *gin.Context) {
	userID, _ := c.Get("userID")

	liste := []Projet{}
	if err := db.Where("utilisateur_id = ?", uint(userID.(float64))).Order("created_at DESC").Find(&liste).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "Impossible de récupérer vos projets"})
		return
	}
	c.JSON(http.StatusOK, liste)
}

func creerProjet(c *gin.Context) {
	var in ProjetInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}

	if in.Titre == "" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "titre requis"})
		return
	}
	if in.Avancement < 0 || in.Avancement > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "avancement entre 0 et 100"})
		return
	}

	userID, _ := c.Get("userID")

	projet := Projet{
		Titre:         in.Titre,
		Description:   in.Description,
		Avancement:    in.Avancement,
		MisEnAvant:    in.MisEnAvant,
		UtilisateurID: uint(userID.(float64)),
	}

	if err := db.Create(&projet).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}
	c.JSON(http.StatusCreated, projet)
}

func modifierProjet(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	var projet Projet
	if err := db.First(&projet, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "Conteneur introuvable"})
		return
	}

	if projet.UtilisateurID != uint(userID.(float64)) {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "cette notification ne vous appartient pas"})
		return
	}

	var in ProjetInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "Données invalides"})
		return
	}

	if in.Titre == "" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "titre requis"})
		return
	}

	if in.Avancement < 0 || in.Avancement > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "avancement entre 0 et 100"})
		return
	}

	projet.Titre = in.Titre
	projet.Description = in.Description
	projet.Avancement = in.Avancement
	projet.MisEnAvant = in.MisEnAvant

	if err := db.Save(&projet).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "Erreur lors du traitement"})
		return
	}

	c.JSON(http.StatusOK, projet)
}

func supprimerProjet(c *gin.Context) {
	userID, _ := c.Get("userID")
	role, _ := c.Get("role")
	id := c.Param("id")

	var projet Projet
	if err := db.First(&projet, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "projet introuvable"})
		return
	}

	if role != "admin" && projet.UtilisateurID != uint(userID.(float64)) {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "vous ne pouvez supprimer que vos propres projets"})
		return
	}

	if err := db.Delete(&projet).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "suppression impossible"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "projet supprimé"})
}

type AbonnementInput struct {
	Formule string `json:"formule"`
}

func getMonAbonnement(c *gin.Context) {
	userID, _ := c.Get("userID")
	var a Abonnement

	if err := db.Where("utilisateur_id = ? AND statut = ?", uint(userID.(float64)), "ACTIF").Order("created_at DESC").First(&a).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{})
		return
	} else {
		c.JSON(http.StatusOK, a)
	}
}

func resilierAbonnement(c *gin.Context) {
	userID, _ := c.Get("userID")

	resultat := db.Model(&Abonnement{}).Where("utilisateur_id = ? AND statut = ?", uint(userID.(float64)), "ACTIF").Update("statut", "RESILIE")
	if resultat.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "résiliation impossible"})
		return
	}
	if resultat.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "aucun abonnement actif"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "abonnement résilié"})
}

func getMonAbonnementsAdmin(c *gin.Context) {
	var abonnements []Abonnement
	if err := db.Order("id desc").Find(&abonnements).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "impossible de lire les abonnements"})
		return
	}
	c.JSON(http.StatusOK, abonnements)
}

func activerAbonnement(id uint, formule string) error {
	maintenant := time.Now()
	a := Abonnement{
		UtilisateurID: id,
		Formule:       formule,
		DateDebut:     maintenant.Format("02/01/2006"),
		DateFin:       maintenant.AddDate(0, 1, 0).Format("02/01/2006"),
		Statut:        "ACTIF",
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// l'ancien abonnement actif est résilié avant de créer le nouveau
		if err := tx.Model(&Abonnement{}).Where("utilisateur_id = ? AND statut = ?", id, "ACTIF").Update("statut", "RESILIE").Error; err != nil {
			return err
		}
		return tx.Create(&a).Error
	})
}

func choisirAbonnement(c *gin.Context) {
	var in AbonnementInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "données incorrectes"})
		return
	}

	// les formules payantes ne s'activent qu'après un paiement confirmé
	if in.Formule != "GRATUIT" {
		c.JSON(http.StatusPaymentRequired, gin.H{"erreur": "paiement requis pour cette formule"})
		return
	}

	userID, _ := c.Get("userID")
	id := uint(userID.(float64))

	if err := activerAbonnement(id, in.Formule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "enregistrement impossible"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "abonnement activé"})
}

func getFacturesAdmin(c *gin.Context) {
	var factures []Facture
	if err := db.Order("id desc").Find(&factures).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "impossible de lire les factures"})
		return
	}
	c.JSON(http.StatusOK, factures)
}

// version réduite d'un projet, visible par toute la communauté (pas d'email, pas d'id auteur)
type ProjetPublic struct {
	ID          uint    `json:"id"`
	Titre       string  `json:"titre"`
	Description string  `json:"description"`
	Avancement  float64 `json:"avancement"`
	Auteur      string  `json:"auteur"`
	Sponsorise  bool    `json:"sponsorise"`
}

// projets mis en avant par leurs auteurs, visibles par tout utilisateur connecté
func getProjetsEnAvant(c *gin.Context) {
	var projets []Projet
	if err := db.Where("mis_en_avant = ? OR sponsorise = ? ", true, true).Order("created_at DESC").Find(&projets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "Impossible de récupérer les projets"})
		return
	}

	liste := []ProjetPublic{}
	aujourdhui := time.Now().Format("2006-01-02")
	for _, p := range projets {
		actif := p.Sponsorise && p.SponsoriseJusquau >= aujourdhui

		if !p.MisEnAvant && !actif {
			continue
		}

		var auteur Utilisateur
		nom := "Anonyme"
		if err := db.First(&auteur, "id = ?", p.UtilisateurID).Error; err == nil {
			nom = auteur.Nom
		}
		liste = append(liste, ProjetPublic{
			ID:          p.ID,
			Titre:       p.Titre,
			Description: p.Description,
			Avancement:  p.Avancement,
			Auteur:      nom,
			Sponsorise:  actif,
		})
	}

	sort.SliceStable(liste, func(i, j int) bool {
		return liste[i].Sponsorise && !liste[j].Sponsorise
	})
	c.JSON(http.StatusOK, liste)
}

type ResumeFinances struct {
	NombreTransactions int     `json:"nombre_transactions"`
	TotalMontant       float64 `json:"total_montant"`
	TotalCommission    float64 `json:"total_commission"`
	TotalNet           float64 `json:"total_net"`
}

func getFinances(c *gin.Context) {
	var resumeFinances ResumeFinances
	if err := db.Model(&Transaction{}).Where("statut = ? ", "REUSSI").Select("COUNT(*) AS nombre_transactions, COALESCE(SUM(montant),0) AS total_montant, COALESCE(SUM(commission),0) AS total_commission, COALESCE(sum(montant_net),0) AS total_net").Scan(&resumeFinances).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "Impossible de calculer les finances"})
		return
	}
	c.JSON(http.StatusOK, resumeFinances)
}

type TableauBord struct {
	NombreProjets      int     `json:"nombre_projets"`
	AvancementMoyen    float64 `json:"avancement_moyen"`
	ProjetsMisEnAvant  int     `json:"projet_mis_en_avant"`
	ProjetsSponsorises int     `json:"projets_sponsorises"`
	TotalDepense       float64 `json:"total_depense"`
	ObjetsRecuperes    int     `json:"objets_recuperes"`
}

func getTableauBord(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := uint(userID.(float64))

	// réservé à la formule Premium
	var abonnement Abonnement
	if err := db.Where("utilisateur_id = ? AND statut = ? AND formule = ?", id, "ACTIF", "PREMIUM").First(&abonnement).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"erreur": "réservé à la formule Premium"})
		return
	}

	var tb TableauBord

	// projets : nombre, avancement moyen, nombre mis en avant
	if err := db.Model(&Projet{}).Where("utilisateur_id = ?", id).
		Select("COUNT(*) AS nombre_projets, COALESCE(AVG(avancement),0) AS avancement_moyen, COALESCE(SUM(CASE WHEN mis_en_avant = 1 THEN 1 ELSE 0 END),0) AS projets_mis_en_avant").
		Scan(&tb).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "impossible de calculer les projets"})
		return
	}

	// campagnes de publicité encore actives
	var nbSponso int64
	aujourdhui := time.Now().Format("2006-01-02")
	if err := db.Model(&Projet{}).Where("utilisateur_id = ? AND sponsorise = ? AND sponsorise_jusquau >= ?", id, true, aujourdhui).Count(&nbSponso).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "impossible de calculer les campagnes"})
		return
	}
	tb.ProjetsSponsorises = int(nbSponso)

	// total dépensé (paiements réussis)
	if err := db.Model(&Transaction{}).Where("utilisateur_id = ? AND statut = ?", id, "REUSSI").
		Select("COALESCE(SUM(montant),0)").Scan(&tb.TotalDepense).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "impossible de calculer les dépenses"})
		return
	}

	// objets récupérés dans les conteneurs
	var nbRecup int64
	if err := db.Model(&DepotConteneur{}).Where("professionnel_id = ? AND statut = ?", id, "RECUPERE").Count(&nbRecup).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "impossible de calculer les récupérations"})
		return
	}
	tb.ObjetsRecuperes = int(nbRecup)

	c.JSON(http.StatusOK, tb)
}
