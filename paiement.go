package main

import (
	"fmt"
	"math"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jung-kurt/gofpdf"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/checkout/session"
)

var formulesPayantes = map[string]string{"1": "PRO", "2": "PREMIUM"}
var tarifsAbonnement = map[string]float64{"PRO": 15, "PREMIUM": 30}

func payerElement(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"erreur": "utilisateur non identifié"})
		return
	}
	role, _ := c.Get("role")

	var evenement Evenement
	var annonce Annonce
	var formation Formation
	var prestation Prestation
	var projet Projet

	var nomElement string
	var montant float64
	var elementID uint

	id := c.Param("id")
	typeAchat := c.Param("type")
	if typeAchat == "FORMATION" {

		if err := db.First(&evenement, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erreur": "session introuvable"})
			return
		}

		if err := db.First(&formation, evenement.FormationID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erreur": "formation introuvable"})
			return
		}
		if formation.Statut != "VALIDEE" {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "formation non validée"})
			return
		}
		nomElement = formation.Nom
		montant = formation.Tarif
		elementID = evenement.ID

	} else if typeAchat == "ANNONCE" {

		//seul un pro peut payer
		if role != "professionnel" {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "réservé aux professionnels"})
			return
		}

		if err := db.First(&annonce, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erreur": "annonce introuvable"})
			return
		}

		//l'annonce est reservee quand le particulier a accepte
		if annonce.Statut != "RESERVEE" {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "annonce non disponible au paiement"})
			return
		}

		if annonce.NatureAnnonce != "VENTE" {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "annonce n'est pas à vendre "})
			return
		}
		if annonce.PrixVente <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"erreur": "prix invalide"})
			return
		}

		//le pro doit avoir une demande acceptee
		var demande DemandeAnnonce
		if err := db.Where("annonce_id = ? AND professionnel_id = ? AND statut = ?", annonce.ID, uint(userID.(float64)), "ACCEPTEE").First(&demande).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "votre demande n'a pas été acceptée"})
			return
		}

		//pas de double paiement
		var existante Transaction
		if err := db.Where("type_achat = ? AND element_id = ? AND statut = ?", "ANNONCE", annonce.ID, "REUSSI").First(&existante).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{"erreur": "annonce déjà payée"})
			return
		}

		nomElement = annonce.Titre
		montant = annonce.PrixVente
		elementID = annonce.ID
	} else if typeAchat == "EVENEMENT" {

		if err := db.First(&evenement, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erreur": "événement introuvable"})
			return
		}
		if evenement.Tarif <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"erreur": "événement gratuit"})
			return
		}
		nomElement = evenement.Titre
		montant = evenement.Tarif
		elementID = evenement.ID

	} else if typeAchat == "PRESTATION" {

		if err := db.First(&prestation, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erreur": "prestation introuvable"})
			return
		}
		if prestation.Tarif <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"erreur": "prestation gratuite"})
			return
		}
		nomElement = prestation.Nom
		montant = prestation.Tarif
		elementID = prestation.ID
	} else if typeAchat == "PUBLICITE" {

		//seul un pro peut sponsoriser
		if role != "professionnel" {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "réservé aux professionnels"})
			return
		}

		if err := db.First(&projet, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erreur": "projet introuvable"})
			return
		}

		//le projet doit appartenir au pro qui paie
		if projet.UtilisateurID != uint(userID.(float64)) {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "ce projet ne vous appartient pas"})
			return
		}

		//pas de double campagne en cours
		if projet.Sponsorise && projet.SponsoriseJusquau >= time.Now().Format("2006-01-02") {
			c.JSON(http.StatusConflict, gin.H{"erreur": "projet déjà sponsorisé"})
			return
		}

		nomElement = "Publicité : " + projet.Titre
		montant = 100.0 //prix fixé par le serveur
		elementID = projet.ID

	} else if typeAchat == "ABONNEMENT" {

		//seul un pro peut s'abonner
		if role != "professionnel" {
			c.JSON(http.StatusForbidden, gin.H{"erreur": "réservé aux professionnels"})
			return
		}

		formule, ok := formulesPayantes[id]
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"erreur": "formule invalide"})
			return
		}

		//pas de double abonnement identique
		var actuel Abonnement
		if err := db.Where("utilisateur_id = ? AND statut = ? AND formule = ?", uint(userID.(float64)), "ACTIF", formule).First(&actuel).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{"erreur": "vous avez déjà cette formule"})
			return
		}

		n, _ := strconv.Atoi(id)
		nomElement = "Abonnement " + formule
		montant = tarifsAbonnement[formule]
		elementID = uint(n)

	} else {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "type d'achat invalide"})
		return
	}

	//commission payee par l'acheteur en plus du prix
	commission := 0.0
	total := montant

	if typeAchat == "ANNONCE" {
		commission = math.Round(montant*0.10*100) / 100
		total = math.Round((montant+commission)*100) / 100
	}

	transaction := Transaction{
		UtilisateurID: uint(userID.(float64)),
		TypeAchat:     typeAchat,
		ElementID:     elementID,
		SessionStripe: "pending-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		Montant:       total,
		Commission:    commission,
		MontantNet:    montant,
		Statut:        "EN_ATTENTE",
	}

	if err := db.Create(&transaction).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "création impossible"})
		return
	}
	centimes := int64(math.Round(montant * 100))

	params := &stripe.CheckoutSessionParams{
		Mode: stripe.String("payment"),
		LineItems: []*stripe.CheckoutSessionLineItemParams{{
			Quantity: stripe.Int64(1),
			PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
				Currency:   stripe.String("eur"),
				UnitAmount: stripe.Int64(centimes),
				ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
					Name: stripe.String(nomElement),
				},
			},
		}},
		PaymentIntentData: &stripe.CheckoutSessionPaymentIntentDataParams{
			Metadata: map[string]string{
				"transaction_id": strconv.FormatUint(uint64(transaction.ID), 10),
			},
		},
		SuccessURL: stripe.String(os.Getenv("URL_FRONT") + "/paiement/succes?session_id={CHECKOUT_SESSION_ID}"),
		CancelURL:  stripe.String(os.Getenv("URL_FRONT") + "/paiement/annulation?session_id={CHECKOUT_SESSION_ID}"),
	}

	//2e ligne stripe : la commission
	if commission > 0 {
		ligneCommission := &stripe.CheckoutSessionLineItemParams{
			Quantity: stripe.Int64(1),
			PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
				Currency:   stripe.String("eur"),
				UnitAmount: stripe.Int64(int64(math.Round(commission * 100))),
				ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
					Name: stripe.String("Commission UpcycleConnect (10 %)"),
				},
			},
		}
		params.LineItems = append(params.LineItems, ligneCommission)
	}

	s, err := session.New(params)
	if err != nil {
		db.Delete(&transaction)
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "paiement impossible"})
		return
	}

	transaction.SessionStripe = s.ID
	if err := db.Save(&transaction).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "mise à jour impossible"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": s.URL})
}

func paiementSucces(c *gin.Context) {
	sessionID := c.Query("session_id")

	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "session introuvable"})
		return
	}

	s, err := session.Get(sessionID, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "vérification du paiement impossible"})
		return
	}

	if s.PaymentStatus != "paid" {
		c.JSON(http.StatusBadRequest, gin.H{"erreur": "paiement non confirmé"})
		return
	}

	var transaction Transaction
	if err := db.Where("session_stripe = ?", sessionID).First(&transaction).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erreur": "transaction introuvable"})
		return
	}

	if transaction.Statut == "REUSSI" {
		c.File("./static/paiement-succes.html")
		return
	}
	if transaction.TypeAchat == "FORMATION" || transaction.TypeAchat == "EVENEMENT" {
		var inscription Inscription
		inscription.UtilisateurID = transaction.UtilisateurID
		inscription.EvenementID = transaction.ElementID

		if err := db.Create(&inscription).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"erreur": "inscription impossible"})
			return
		}
	}

	if transaction.TypeAchat == "PRESTATION" {
		var reservation Reservation
		reservation.UtilisateurID = transaction.UtilisateurID
		reservation.PrestationID = transaction.ElementID

		if err := db.Create(&reservation).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"erreur": "réservation impossible"})
			return
		}
	}

	//annonce vendue et depot paye
	if transaction.TypeAchat == "ANNONCE" {
		db.Model(&Annonce{}).Where("id = ?", transaction.ElementID).Update("statut", "VENDU")
		db.Model(&DepotConteneur{}).Where("annonce_id = ?", transaction.ElementID).Update("paye", true)
	}

	if transaction.TypeAchat == "PUBLICITE" {
		fin := time.Now().AddDate(0, 1, 0).Format("2006-01-02")
		db.Model(&Projet{}).Where("id = ?", transaction.ElementID).Updates(map[string]interface{}{
			"sponsorise":         true,
			"sponsorise_jusquau": fin,
		})
	}

	//abonnement payé : on l'active
	if transaction.TypeAchat == "ABONNEMENT" {
		formule := formulesPayantes[strconv.Itoa(int(transaction.ElementID))]
		if err := activerAbonnement(transaction.UtilisateurID, formule); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"erreur": "activation de l'abonnement impossible"})
			return
		}
	}

	transaction.Statut = "REUSSI"

	if err := db.Save(&transaction).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erreur": "mise à jour impossible"})
		return
	}

	creerFacture(transaction)

	c.File("./static/paiement-succes.html")
}

func paiementAnnulation(c *gin.Context) {
	sessionID := c.Query("session_id")

	if sessionID != "" {
		var transaction Transaction

		if err := db.Where("session_stripe = ?", sessionID).First(&transaction).Error; err == nil {

			if transaction.Statut == "EN_ATTENTE" {
				transaction.Statut = "ANNULE"
				db.Save(&transaction)
			}
		}
	}

	c.Redirect(http.StatusSeeOther, "/static/paiement-annulation.html")
}

func creerFacture(transaction Transaction) {
	var facture Facture
	if err := db.Where("transaction_id = ?", transaction.ID).First(&facture).Error; err == nil {
		return
	}

	description := ""
	vendeurID := uint(0)
	vendeurNom := "UpcycleConnect"

	if transaction.TypeAchat == "ANNONCE" {
		var annonce Annonce
		if err := db.First(&annonce, transaction.ElementID).Error; err != nil {
			return
		}
		description = annonce.Titre
		vendeurID = annonce.UtilisateurID

		var vendeur Utilisateur
		db.First(&vendeur, vendeurID)
		vendeurNom = vendeur.Nom
	}

	if transaction.TypeAchat == "EVENEMENT" {
		var evenement Evenement
		if err := db.First(&evenement, transaction.ElementID).Error; err != nil {
			return
		}
		description = "Evenement" + evenement.Titre
	}

	if transaction.TypeAchat == "FORMATION" {
		var evenement Evenement
		if err := db.First(&evenement, transaction.ElementID).Error; err != nil {
			return
		}
		var formation Formation
		if err := db.First(&formation, evenement.FormationID).Error; err != nil {
			return
		}
		description = "Formation : " + formation.Nom
	}

	if transaction.TypeAchat == "PRESTATION" {
		var prestation Prestation
		if err := db.First(&prestation, transaction.ElementID).Error; err != nil {
			return
		}
		description = "Prestation : " + prestation.Nom
	}

	if transaction.TypeAchat == "PUBLICITE" {
		var projet Projet
		if err := db.First(&projet, transaction.ElementID).Error; err != nil {
			return
		}
		description = "Publicite : " + projet.Titre
	}

	if transaction.TypeAchat == "ABONNEMENT" {
		description = "Abonnement : " + formulesPayantes[strconv.Itoa(int(transaction.ElementID))]
	}

	var acheteur Utilisateur
	db.First(&acheteur, transaction.UtilisateurID)

	os.MkdirAll("factures", 0755)
	chemin := fmt.Sprintf("factures/facture-%d.pdf", transaction.ID)

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, fmt.Sprintf("Facture n %d - UpcycleConnect", transaction.ID))
	pdf.Ln(20)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, "Date : "+time.Now().Format("02/01/2006"))
	pdf.Ln(10)
	pdf.Cell(40, 10, "Vendeur : "+vendeurNom) // quelle variable contient le nom du vendeur ?
	pdf.Ln(10)
	pdf.Cell(40, 10, "Acheteur : "+acheteur.Nom) // quel champ de acheteur ?
	pdf.Ln(10)
	pdf.Cell(40, 10, "Objet : "+description) // quelle variable contient la description ?
	pdf.Ln(15)
	pdf.Cell(40, 10, fmt.Sprintf("Prix : %.2f EUR", transaction.MontantNet))
	pdf.Ln(10)
	pdf.Cell(40, 10, fmt.Sprintf("Commission UpcycleConnect : %.2f EUR", transaction.Commission))
	pdf.Ln(10)
	pdf.Cell(40, 10, fmt.Sprintf("Total paye : %.2f EUR", transaction.Montant))

	pdf.OutputFileAndClose(chemin)

	nouvelle := Facture{
		TransactionID: transaction.ID,
		AcheteurID:    transaction.UtilisateurID,
		VendeurID:     vendeurID,
		Description:   description,
		Prix:          transaction.MontantNet,
		Commission:    transaction.Commission,
		Montant:       transaction.Montant,
		Fichier:       chemin,
	}
	db.Create(&nouvelle)

}
