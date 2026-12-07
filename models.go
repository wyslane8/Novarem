package main

import "gorm.io/gorm"

//gorm.model = raccouri qui ajoute 4 champs invisible (id, created at, updatedAt deletedat) comment on sait quelle ssont les champs en question?
//`json:"-"` le - renvoie a gin de ne jamais renvoyer ce champ dans une réponse JSON c'est pour des raisons de sécurité, on veut pas que le mdp parte dans une reponse API par erreur

type Utilisateur struct {
	gorm.Model
	Nom        string `json:"nom"`
	Email      string `json:"email" gorm:"unique"`
	MotDePasse string `json:"mot_de_passe"`
	Role       string `json:"role"`
	Actif      bool   `json:"actif" gorm:"default:true"` // nv user actif par defaut
	TutorielVu bool   `json:"tutoriel_vu"`
}

type CategoriePrestation struct {
	gorm.Model
	Nom         string `json:"nom"`
	Description string `json:"description"`
}

type Prestation struct {
	gorm.Model
	Nom         string  `json:"nom"`
	Description string  `json:"description"`
	TypeOffre   string  `json:"type_offre"`
	Tarif       float64 `json:"tarif"`
	CapaciteMax int     `json:"capacite_max"`
}

type Evenement struct {
	gorm.Model
	Titre          string  `json:"titre"`
	Description    string  `json:"description"`
	DateHeureDebut string  `json:"date_heure_debut"`
	DureeMinutes   int     `json:"duree_minutes"`
	CapaciteMax    int     `json:"capacite_max"`
	Tarif          float64 `json:"tarif"`
	FormationID    uint    `json:"formation_id"`
}

type Annonce struct {
	gorm.Model
	Titre           string  `json:"titre"`
	Description     string  `json:"description"`
	DatePublication string  `json:"date_publication"`
	TypeAnnonce     string  `json:"type_annonce"`
	NatureAnnonce   string  `json:"nature_annonce"`
	PrixVente       float64 `json:"prix_vente"`
	Statut          string  `json:"statut"`
	UtilisateurID   uint    `json:"utilisateur_id"`
}

type DemandeAnnonce struct {
	gorm.Model
	AnnonceID       uint   `json:"annonce_id"`
	ProfessionnelID uint   `json:"professionnel_id"`
	ParticulierID   uint   `json:"particulier_id"`
	Statut          string `json:"statut"`
}

type Inscription struct {
	gorm.Model
	UtilisateurID uint `json:"utilisateur_id" gorm:"uniqueIndex:idx_inscription"`
	EvenementID   uint `json:"evenement_id" gorm:"uniqueIndex:idx_inscription"`
}

type DepotConteneur struct {
	gorm.Model
	Titre           string `json:"titre"`
	Description     string `json:"description"`
	Statut          string `json:"statut"`
	CodeOuverture   string `json:"code_ouverture"`
	CodeBarres      string `json:"code_barres"`
	UtilisateurID   uint   `json:"utilisateur_id"`
	AnnonceID       uint   `json:"annonce_id"`
	ProfessionnelID uint   `json:"professionnel_id"`
	Paye            bool   `json:"paye"`
}
type Reservation struct {
	gorm.Model
	UtilisateurID uint `json:"utilisateur_id"`
	PrestationID  uint `json:"prestation_id"`
}

type DemandeRecuperation struct {
	gorm.Model
	ConteneurID     uint   `json:"conteneur_id"`
	ProfessionnelID uint   `json:"professionnel_id"`
	ParticulierID   uint   `json:"particulier_id"`
	Statut          string `json:"statut"`
}

type Transaction struct {
	gorm.Model
	UtilisateurID uint    `json:"utilisateur_id"`
	TypeAchat     string  `json:"type_achat"`
	ElementID     uint    `json:"element_id"`
	SessionStripe string  `json:"session_stripe" gorm:"uniqueIndex"`
	Montant       float64 `json:"montant"`
	Commission    float64 `json:"commission"`
	MontantNet    float64 `json:"montant_net"`
	Statut        string  `json:"statut"`
}

type Formation struct {
	gorm.Model
	Nom           string  `json:"nom"`
	Description   string  `json:"description"`
	Tarif         float64 `json:"tarif"`
	Statut        string  `json:"statut" gorm:"default:EN_ATTENTE"`
	UtilisateurID uint    `json:"utilsateur_id"`
}

type Facture struct {
	gorm.Model
	TransactionID uint    `json:"transaction_id" gorm:"uniqueIndex"`
	AcheteurID    uint    `json:"acheteur_id"`
	VendeurID     uint    `json:"vendeur_id"`
	Description   string  `json:"description"`
	Prix          float64 `json:"prix"`
	Commission    float64 `json:"commission"`
	Montant       float64 `json:"montant"`
	Fichier       string  `json:"fichier"`
}

type Conseil struct {
	gorm.Model
	Titre   string `json:"titre"`
	Contenu string `json:"contenu"`
}

type Actualite struct {
	gorm.Model
	Titre   string `json:"titre"`
	Contenu string `json:"contenu"`
}

type SujetForum struct {
	gorm.Model
	Titre     string `json:"titre"`
	Contenu   string `json:"contenu"`
	AuteurID  uint   `json:"auteur_id"`
	AuteurNom string `json:"auteur_nom"`
}

type MessageForum struct {
	gorm.Model
	Sujet     string `json:"sujet"`
	Contenu   string `json:"contenu"`
	AuteurID  uint   `json:"auteur_id"`
	AuteurNom string `json:"auteur_nom"`
	SujetID   uint   `json:"sujet_id"`
}

type Notification struct {
	gorm.Model
	UtilisateurID uint   `json:"utilisateur_id"`
	Titre         string `json:"titre"`
	Message       string `json:"message"`
	Lue           bool   `json:"lue"`
}

type Projet struct {
	gorm.Model
	Titre             string  `json:"titre"`
	Description       string  `json:"description"`
	Avancement        float64 `json:"avancement"`
	MisEnAvant        bool    `json:"mis_en_avant"`
	UtilisateurID     uint    `json:"utilisateur_id"`
	Sponsorise        bool    `json:"sponsorise"`
	SponsoriseJusquau string  `json:"sponsorise_jusquau"`
}

type Abonnement struct {
	gorm.Model
	UtilisateurID uint   `json:"utilisateur_id"`
	Formule       string `json:"formule"`
	DateDebut     string `json:"date_debut"`
	DateFin       string `json:"date_fin"`
	Statut        string `json:"statut"`
}
