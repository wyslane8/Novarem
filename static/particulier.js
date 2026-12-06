const token = localStorage.getItem("token");
const role = localStorage.getItem("role");

if (!token || role !== "particulier") {
    window.location.href = "/";
}


async function afficherResultat(reponse) {
    if (reponse.ok) {
        alert("Enregistré");
    } else if (reponse.status === 404) {
        alert("Fonctionnalité bientôt disponible");
    } else {
        const data = await reponse.json();
        alert(data.erreur);
    }
}

//Section 
function afficherSection(nom) {
    document.querySelectorAll("section").forEach(s => s.style.display = "none");
    document.getElementById("section-" + nom).style.display = "block";

    //certaines sections chargent leurs données seulement quand on clique dessus
    if (nom === "depot") chargerAnnonces();
    if (nom === "profil") chargerProfil();
    if (nom === "catalogue") chargerCatalogue();
    if (nom === "conseil") chargerConseils();
    if (nom === "prestations") chargerPrestation();
    if (nom === "evenements") chargerEvenements();
    if (nom === "conteneur") chargerConteneurs();
    if (nom === "accueil") chargerAccueil();
    if (nom === "forum") {
        chargerSujets();
        fermerSujet();
    }
    if (nom == "projets") chargerProjets();
    if (nom === "actualites") chargerActualites();
    if (nom === "factures") chargerFactures();
    if (nom === "demandes") chargerDemandesAnnonces();
    if (nom === "profil") chargerProfil();
    if (nom === "notifications") chargerNotifications()
        
}

document.querySelectorAll("[data-section]").forEach(bouton => {
    bouton.addEventListener("click", () => afficherSection(bouton.dataset.section));
});


afficherSection("accueil");


//Deconnexion
document.getElementById("btn-logout").addEventListener("click", () => {
    localStorage.removeItem("token");
    localStorage.removeItem("role");
    window.location.href = "/";
});


// Profil
async function chargerProfil() {
    const reponse = await fetch("/profil", {
        headers: { "Authorization": "Bearer " + token }
    });
    const profil = await reponse.json();
    document.getElementById("profil-affiche-nom").textContent = profil.nom;
    document.getElementById("profil-affiche-email").textContent = profil.email;
    document.getElementById("profil-nom").value = profil.nom;
    document.getElementById("profil-email").value = profil.email;
    document.getElementById("profil-mdp").value = "";

    document.getElementById("profil-affiche-role").textContent = profil.role;
    const date = new Date(profil.CreatedAt);
    document.getElementById("profil-affiche-date").textContent = date.toLocaleDateString("fr-FR");

}

document.getElementById("form-profil").addEventListener("submit", async function (e) {
    e.preventDefault();
    const nouveauProfil = {
        nom: document.getElementById("profil-nom").value,
        email: document.getElementById("profil-email").value,
        mot_de_passe: document.getElementById("profil-mdp").value
    };
    const reponse = await fetch("/profil", {
        method: "PUT",
        headers: {
            "Content-Type": "application/json",
            "Authorization": "Bearer " + token
        },
        body: JSON.stringify(nouveauProfil)
    });
    if (reponse.ok) {
        alert("Profil mis à jour");
        chargerProfil();
    } else {
        const data = await reponse.json();
        alert(data.erreur);
    }
});

// trad

async function traduire(langue) {
    const reponse = await fetch(`/static/${langue}.json`);
    const textes = await reponse.json();

    document.querySelectorAll("[data-i18n]").forEach(element => {
        const cle = element.getAttribute("data-i18n");
        element.textContent = textes[cle];
    });

    document.querySelectorAll("[data-i18n-placeholder]").forEach(element => {
        const cle = element.getAttribute("data-i18n-placeholder");
        element.placeholder = textes[cle];
    });
}

//Mes annonces 

async function chargerAnnonces() {
    const reponse = await fetch("/mesannonces", {
        headers: { "Authorization": "Bearer " + token }
    });
    const annonce = await reponse.json();
    const tbody = document.getElementById("tableau-depots");
    tbody.innerHTML = "";
    if (!annonce || annonce.length === 0) {
        tbody.innerHTML = `<tr><td colspan="6" class="text-muted">Aucune annonce pour l'instant.</td></tr>`;
        return;
    }
    annonce.forEach(u => {
        let prix = u.prix_vente + "€";
        if (u.nature_annonce === "DON") {
            prix = "Don";
        }
        const ligne = `
            <tr>
                <td>${u.titre}</td>
                <td>${u.description}</td>
                <td>${u.type_annonce}</td>
                <td>${prix}</td>
                <td>${u.statut}</td>
                <td>
                    <button onclick="supprimerAnnonce(${u.ID})" class="btn btn-danger btn-sm">Supprimer</button>
                </td>
            </tr>
        `;
        tbody.innerHTML += ligne;
    });

}

async function supprimerAnnonce(id) {
    if (!confirm("Voulez-vous vraiment supprimer cette annonce ?")) {
        return;
    }
    await fetch(`/annonces/${id}`, {
        method: "DELETE",
        headers: { "Authorization": "Bearer " + token }
    });
    chargerAnnonces();
}


document.getElementById("form-depot").addEventListener("submit", async function (e) {
    e.preventDefault();

    const nouvelAnnonce = {
        titre: document.getElementById("depot-titre").value,
        description: document.getElementById("depot-description").value,
        type_annonce: document.getElementById("depot-type").value,
        nature_annonce: document.getElementById("depot-nature").value,
        prix_vente: parseFloat(document.getElementById("depot-prix").value)
    };


    const reponse = await fetch("/annonces", {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            "Authorization": "Bearer " + token
        },
        body: JSON.stringify(nouvelAnnonce)
    });

    await afficherResultat(reponse);
    if (reponse.ok) {
        document.getElementById("form-depot").reset();
        champPrix.disabled = false;
    }
    chargerAnnonces();
});


const natureAnnonce = document.getElementById("depot-nature");
const champPrix = document.getElementById("depot-prix");

natureAnnonce.addEventListener("change", function () {
    if (natureAnnonce.value === "DON") {
        champPrix.value = 0;
        champPrix.disabled = true;
    } else {
        champPrix.value = "";
        champPrix.disabled = false;
    }
});

const TAUX_COMMISSION = 0.10;

function majInfoCommission() {
    const info = document.getElementById("info-commission");
    const prix = parseFloat(champPrix.value);
    if (natureAnnonce.value === "VENTE" && prix > 0) {
        const commission = prix * TAUX_COMMISSION;
        info.textContent = "Vous recevrez " + prix.toFixed(2) + " €. L'acheteur paiera en plus "
            + commission.toFixed(2) + " € de commission UpcycleConnect, soit "
            + (prix + commission).toFixed(2) + " € au total.";
    } else {
        info.textContent = "";
    }
}

champPrix.addEventListener("input", majInfoCommission);
natureAnnonce.addEventListener("change", majInfoCommission);

// catalogue 

let toutLeCatalogue = [];
async function chargerCatalogue() {
    const reponse = await fetch("/catalogue");
    toutLeCatalogue = await reponse.json();
    if (!toutLeCatalogue) {
        toutLeCatalogue = []
    }
    afficherCatalogue();
}

function afficherCatalogue() {
    const recherche = document.getElementById("recherche-catalogue").value.toLowerCase();
    const categorie = document.getElementById("filtre-categorie").value;
    const tbody = document.getElementById("tableau-catalogue");
    tbody.innerHTML = "";
    if (toutLeCatalogue.length === 0) {
        tbody.innerHTML = `<tr><td colspan="5" class="text-muted">Le catalogue n'est pas disponible pour le moment.</td></tr>`;
        return;
    }
    toutLeCatalogue.forEach(u => {
        if (categorie !== "" && u.type_annonce !== categorie) {
            return
        }
        if (!u.titre.toLowerCase().includes(recherche)) {
            return
        }
        let prix = u.prix_vente + "€";
        if (u.nature_annonce === "DON") {
            prix = "Don";
        }
        const action = "-"
        const ligne = `
            <tr>
                <td>${u.titre}</td>
                <td>${u.description}</td>
                <td>${u.type_annonce}</td>
                <td>${prix}</td>
                <td>${action}</td>
            </tr>
        `;
        tbody.innerHTML += ligne;
    });

    if (tbody.innerHTML === "") {
        tbody.innerHTML = `<tr><td colspan="5" class="text-muted">Aucune annonce trouvée.</td></tr>`;
    }
}

document.getElementById("recherche-catalogue").addEventListener("input", afficherCatalogue)
document.getElementById("filtre-categorie").addEventListener("change", afficherCatalogue)


// conseils

async function chargerConseils() {
    const reponse = await fetch("/conseils");
    const conseils = await reponse.json();
    const div = document.getElementById("liste-conseils");
    div.innerHTML = "";
    if (!conseils || conseils.length === 0) {
        div.innerHTML = `<p class ="text-muted">Aucun conseil pour l'instant.</p>`;
        return
    }

    conseils.forEach(c => {
        div.innerHTML += `
           <div class = "card mb-3">
                <div class = "card-body">
                    <h5 class = "card-title">${c.titre}</h5>
                    <p class="card-text">${c.contenu}</p>
                </div>
            </div>`;
    });
}

//prestations

async function chargerPrestation() {
    const reponse = await fetch("/prestations");
    const prestation = await reponse.json();
    const div = document.getElementById("liste-prestations");
    div.innerHTML = "";
    if (!prestation || prestation.length === 0) {
        div.innerHTML = `<p class ="text-muted">Aucune prestation pour l'instant.</p>`;
        return
    }

    prestation.forEach(p => {
        let prix = p.tarif + "€";
        if (p.tarif === 0) {
            prix = "Gratuit";
        }
        div.innerHTML += `
           <div class = "card mb-3">
                <div class = "card-body">
                    <h5 class = "card-title">${p.nom}</h5>
                    <p class="card-text">${p.description}</p>
                    <p class="card-text">${p.type_offre}</p>
                    <p class="card-text">${p.capacite_max}</p>
                    <p class="card-text">${prix}</p>
                    <button onclick="reserverPrestation(${p.ID}, ${p.tarif})" class="btn btn-primary btn-sm">Réserver</button>

                </div>
            </div>`;
    });
}


async function reserverPrestation(id, tarif) {
    //si payant on passe par stripe
    if (tarif > 0) {
        const reponsePaiement = await fetch(`/paiement/PRESTATION/${id}`, {
            method: "POST",
            headers: { "Authorization": "Bearer " + token }
        });
        if (reponsePaiement.ok) {
            const data = await reponsePaiement.json();
            window.location.href = data.url;
        } else {
            await afficherResultat(reponsePaiement);
        }
        return;
    }

    //sinon reservation gratuite
    const reponse = await fetch(`/reservations`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            "Authorization": "Bearer " + token
        },
        body: JSON.stringify({ prestation_id: id })
    });

    await afficherResultat(reponse)
}


// events 



async function chargerEvenements() {
    const reponse = await fetch("/evenements");
    const evenement = await reponse.json();
    const div = document.getElementById("liste-evenements-dispo");
    div.innerHTML = "";
    if (!evenement || evenement.length === 0) {
        div.innerHTML = `<p class ="text-muted">Aucun evenement pour l'instant.</p>`;
        return
    }
    const response = await fetch("/mes-inscriptions", {
        headers: { "Authorization": "Bearer " + token }
    });
    let mesInscriptions = await response.json();
    if (!mesInscriptions) {
        mesInscriptions = []
    }


    for (const e of evenement) {
        const reponsePlaces = await fetch(`/evenements/${e.ID}/places`)
        const places = await reponsePlaces.json();
        const restantes = e.capacite_max - places.inscrits

        //prix de l'evenement
        let prix = e.tarif + "€";
        if (e.tarif === 0) {
            prix = "Gratuit";
        }

        let bouton = `<button onclick="inscrireEvenement(${e.ID}, ${e.tarif})" class="btn btn-primary btn-sm">S'inscrire</button>`;
        if (mesInscriptions.find(i => i.ID === e.ID)) {
            bouton = `<span class = "badge bg-success">Inscrit</span>`;
        } else if (restantes <= 0) {
            bouton = `<span class = "badge bg-danger">Complet</span>`;

        }
        div.innerHTML += `
           <div class = "card mb-3">
                <div class = "card-body">
                    <h5 class = "card-title">${e.titre}</h5>
                    <p class="card-text">${e.description}</p>
                    <p class="card-text"> Date :${e.date_heure_debut}</p>
                    <p class="card-text"> Durée :${e.duree_minutes} minutes </p>
                    <p class="card-text">Prix : ${prix}</p>
                    <p class="card-text">Places restantes : ${restantes} / ${e.capacite_max}</p>
                    ${bouton}
                </div>
            </div>`;
    };
}


async function inscrireEvenement(id, tarif) {
    //evenement payant : on passe par stripe
    if (tarif > 0) {
        const reponse = await fetch(`/paiement/EVENEMENT/${id}`, {
            method: "POST",
            headers: { "Authorization": "Bearer " + token }
        });
        if (reponse.ok) {
            const data = await reponse.json();
            window.location.href = data.url;
        } else {
            await afficherResultat(reponse);
        }
        return;
    }

    const reponse = await fetch(`/inscriptions`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            "Authorization": "Bearer " + token
        },
        body: JSON.stringify({ evenement_id: id })
    });

    await afficherResultat(reponse)
    chargerEvenements();
}

//conteneur 


async function voirCodeBarres(id) {
    const reponse = await fetch(`/conteneur/${id}/code-barres`, {
        headers: { "Authorization": "Bearer " + token }
    });
    if (!reponse.ok) {
        const data = await reponse.json();
        alert(data.erreur || "Code-barres indisponible");
        return;
    }
    const blob = await reponse.blob();
    document.getElementById(`code-barres-${id}`).src = URL.createObjectURL(blob);
}

async function chargerConteneurs() {
    const reponse = await fetch("/depotmesconteneurs", {
        headers: { "Authorization": "Bearer " + token }
    });
    const depots = await reponse.json();
    const div = document.getElementById("liste-conteneurs");
    div.innerHTML = "";

    if (!depots || depots.length === 0) {
        div.innerHTML = `<p class ="text-muted">Aucun conteneur pour l'instant.</p>`;
        return;
    }
    depots.forEach(d => {
        let codes = "";

        if (d.statut === "VALIDE") {
            codes = `
            <p class="card-text">Code-barres : ${d.code_barres}</p>
            <p class="card-text">Code d'ouverture : ${d.code_ouverture}</p>
                        <button onclick="telechargerPDF(${d.ID})" class="btn btn-primary btn-sm me-1">
                Justificatif PDF
            </button>
            <button onclick="voirCodeBarres(${d.ID})" class="btn btn-outline-dark btn-sm">
                Voir le code-barres
            </button>
            <div class="mt-3"><img id="code-barres-${d.ID}" alt="" style="max-width:100%"></div>`;
        }

        div.innerHTML += `
        <div class="card mb-3">
            <div class="card-body">
                <h5 class="card-title">${d.titre}</h5>
                <p class="card-text">${d.description}</p>
                <p class="card-text">Statut : ${d.statut}</p>
                ${codes}
            </div>
        </div>`;
    });


}

async function telechargerPDF(id) {
    const reponse = await fetch(`/conteneur/${id}/pdf`, {
        headers: { "Authorization": "Bearer " + token }
    });

    if (!reponse.ok) {
        await afficherResultat(reponse);
        return;
    }

    const fichier = await reponse.blob();
    const lien = document.createElement("a");
    lien.href = URL.createObjectURL(fichier);
    lien.download = "justificatif-" + id + ".pdf";
    lien.click();
}


async function chargerDemandesAnnonces() {
    const headers = {
        "Authorization": "Bearer " + token
    };

    const reponse = await fetch("/mes-demandes-annonces", { headers });
    const demandes = await reponse.json();

    const div = document.getElementById("accueil-demandes");
    div.innerHTML = "";

    if (!demandes || demandes.length === 0) {
        div.innerHTML = `<p class="text-muted">Aucune demande reçue pour l'instant.</p>`;
        return;
    }

    const reponseAnnonces = await fetch("/mesannonces", { headers });
    let annonces = await reponseAnnonces.json();
    if (!annonces) annonces = [];

    demandes.forEach(d => {
        const annonce = annonces.find(a => a.ID === d.annonce_id);

        let boutons = "";

        if (d.statut === "EN_ATTENTE") {
            boutons = `
                <button onclick="repondreDemandeAnnonce(${d.ID}, 'ACCEPTEE')"
                    class="btn btn-success btn-sm">Accepter</button>

                <button onclick="repondreDemandeAnnonce(${d.ID}, 'REFUSEE')"
                    class="btn btn-outline-danger btn-sm">Refuser</button>
            `;
        } else if (d.statut === "ACCEPTEE") {
            boutons = `<span class="text-success">Demande acceptée</span>`;
        } else {
            boutons = `<span class="text-danger">Demande refusée</span>`;
        }

        div.innerHTML += `
            <div class="card mb-3">
                <div class="card-body">
                    <h5>${annonce ? annonce.titre : "Annonce n°" + d.annonce_id}</h5>
                    <p>Professionnel n°${d.professionnel_id}</p>
                    <p>Statut : <strong>${d.statut}</strong></p>
                    ${boutons}
                </div>
            </div>
        `;
    });
}

async function repondreDemandeAnnonce(id, statut) {
    if (!confirm("Confirmer votre réponse ?")) {
        return;
    }

    const reponse = await fetch(`/demandes-annonces/${id}`, {
        method: "PUT",
        headers: {
            "Content-Type": "application/json",
            "Authorization": "Bearer " + token
        },
        body: JSON.stringify({ statut: statut })
    });

    await afficherResultat(reponse);

    if (reponse.ok) {
        await chargerDemandesAnnonces();
    }
}

//accueil

async function chargerAccueil() {

    const headers = {
        "Authorization": "Bearer " + token
    };

    // Profil
    const reponse = await fetch("/profil", { headers });
    const profil = await reponse.json();
    document.getElementById("accueil-nom").textContent = profil.nom;

    // Score
    const reponseScore = await fetch("/score", { headers });
    const data = await reponseScore.json();

    document.getElementById("score-valeur").textContent = data.score;
    document.getElementById("score-barre").style.width =
        Math.min(data.score, 100) + "%";

    const reponseImpact = await fetch("/impact", { headers });
    const impact = await reponseImpact.json();
    document.getElementById("impact-dechets").textContent = impact.dechets_evites_kg;
    document.getElementById("impact-co2").textContent = impact.co2_evite_kg;

    // Annonces
    const reponseAnnonces = await fetch("/mesannonces", { headers });
    let annonces = await reponseAnnonces.json();
    if (!annonces) annonces = []
    document.getElementById("accueil-nombre-annonces").textContent = annonces.length

    const divAnnonces = document.getElementById("accueil-depots");
    divAnnonces.innerHTML = "";

    if (!annonces || annonces.length === 0) {
        divAnnonces.innerHTML =
            `<p class="text-muted">Aucune annonce pour l'instant.</p>`;
    } else {
        annonces.slice(0, 5).forEach(a => {
            divAnnonces.innerHTML += `
                <div class="card mb-2">
                    <div class="card-body d-flex justify-content-between">
                        <strong>${a.titre}</strong>
                        <span class="badge bg-secondary">${a.statut}</span>
                    </div>
                </div>
            `;
        });

    }
    // Planning
    const reponsePlanning = await fetch("/mes-inscriptions", { headers });
    const planning = await reponsePlanning.json();

    const divPlanning = document.getElementById("accueil-planning");
    divPlanning.innerHTML = "";

    if (!planning || planning.length === 0) {
        divPlanning.innerHTML =
            `<p class="text-muted">Rien de prévu pour l'instant.</p>`;
    } else {
        planning.forEach(p => {
            divPlanning.innerHTML += `
                <p>${p.date_heure_debut} : ${p.titre}</p>
            `;
        });
    }

    // Reservations de prestations
    const reponseResa = await fetch("/mes-reservations", { headers });
    const reservations = await reponseResa.json();

    const divResa = document.getElementById("accueil-reservations");
    divResa.innerHTML = "";

    if (!reservations || reservations.length === 0) {
        divResa.innerHTML = `<p class="text-muted">Aucune réservation pour l'instant.</p>`;
    } else {
        reservations.forEach(r => {
            divResa.innerHTML += `<p>Prestation n°${r.prestation_id}</p>`;
        });
    }

}
//tuto 
const etapesTuto = [
    {
        titre: "Bienvenue sur Upcycle Connect",
        texte: "Bienvenue sur votre espace particulier ! Découvrez les fonctionnalités de la plateforme."
    },
    {
        titre: "Mes annonces",
        texte: "Consultez et gérez vos annonces de vente, de don et de récupération."
    },
    {
        titre: "Dépôts en conteneur",
        texte: "Déclarez vos dépôts en conteneur et suivez leur validation."
    },
    {
        titre: "Événements et formations",
        texte: "Découvrez les événements et formations proposés et inscrivez-vous."
    },
    {
        titre: "Mon score",
        texte: "Suivez votre score et découvrez votre contribution à l'économie circulaire."
    },
];

let numeroEtape = 0
function afficherEtapeTuto() {
    const etape = etapesTuto[numeroEtape];
    document.getElementById("tuto-titre").textContent = etape.titre
    document.getElementById("tuto-texte").textContent = etape.texte
}

function ouvrirTuto() {
    numeroEtape = 0
    afficherEtapeTuto()
    document.getElementById("tuto-overlay").classList.remove("d-none")
}

function fermerTuto() {
    document.getElementById("tuto-overlay").classList.add("d-none")
    fetch("/tutoriel-vu", {
        method: "PUT",
        headers: { "Authorization": "Bearer " + token }
    })
}

document.getElementById("tuto-suivant").addEventListener("click", () => {
    numeroEtape = numeroEtape + 1
    if (numeroEtape < etapesTuto.length) {
        afficherEtapeTuto();
    } else {
        fermerTuto();
    }
});

document.getElementById("btn-revoir-tuto").addEventListener("click", () => {
    ouvrirTuto();
});

document.getElementById("tuto-passer").addEventListener("click", () => {
    fermerTuto();
});

async function verifierTuto() {
    const reponse = await fetch("/profil", {
        headers: { "Authorization": "Bearer " + token }
    })
    const profil = await reponse.json()
    if (!profil.tutoriel_vu) {
        ouvrirTuto()
    }
}
verifierTuto()

//forum

async function chargerSujets() {
    const reponse = await fetch("/forum/sujets", {
        headers: { "Authorization": "Bearer " + token }
    });
    const div = document.getElementById("liste-sujets");
    div.innerHTML = "";
    if (!reponse.ok) {
        div.innerHTML = `<p class ="text-muted">Back pas encore finalisé</p>`;
        return
    }
    const sujet = await reponse.json();
    if (!sujet || sujet.length === 0) {
        div.innerHTML = `<p class="text-muted">Aucun sujet pour l'instant.</p>`;
        return;
    }

    sujet.forEach(s => {
        div.innerHTML += `
           <div class = "card mb-3">
                <div class = "card-body">
                    <h5 class = "card-title">${s.titre}</h5>
                    <p class="card-text">${s.auteur_nom}</p>
                    <button onclick="ouvrirSujet(${s.ID})" class="btn btn-outline-primary btn-sm">Voir</button>
                </div>
            </div>`;
    });
}

document.getElementById("form-sujet").addEventListener("submit", async function (e) {
    e.preventDefault();

    const nouveauSujet = {
        titre: document.getElementById("sujet-titre").value,
        contenu: document.getElementById("sujet-contenu").value
    };

    const reponse = await fetch("/forum/sujets", {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            "Authorization": "Bearer " + token
        },
        body: JSON.stringify(nouveauSujet)
    });

    await afficherResultat(reponse);
    document.getElementById("form-sujet").reset();
    chargerSujets();
});

let idSujetOuvert = null;

function ouvrirSujet(id) {
    idSujetOuvert = id;
    document.getElementById("forum-liste").classList.add("d-none");
    document.getElementById("forum-sujet").classList.remove("d-none");
    chargerMessages();
}

function fermerSujet() {
    idSujetOuvert = null;
    document.getElementById("forum-sujet").classList.add("d-none");
    document.getElementById("forum-liste").classList.remove("d-none");
}

document.getElementById("btn-retour-forum").addEventListener("click", fermerSujet)

async function chargerMessages() {
    const reponse = await fetch(`/forum/sujets/${idSujetOuvert}/messages`, {
        headers: { "Authorization": "Bearer " + token }
    });
    const div = document.getElementById("liste-messages");
    div.innerHTML = "";
    if (!reponse.ok) {
        div.innerHTML = `<p class ="text-muted">Back pas encore finalisé</p>`;
        return
    }
    const message = await reponse.json();
    if (!message || message.length === 0) {
        div.innerHTML = `<p class="text-muted">Aucun message pour l'instant.</p>`;
        return;
    }

    message.forEach(m => {
        div.innerHTML += `
           <div class = "card mb-3">
                <div class = "card-body">
                    <h5 class = "card-title">${m.contenu}</h5>
                    <p class="card-text">${m.auteur_nom}</p>

                </div>
            </div>`;
    });
}


document.getElementById("form-message").addEventListener("submit", async function (e) {
    e.preventDefault();

    const nouveauMessage = {
        contenu: document.getElementById("message-contenu").value
    };

    const reponse = await fetch(`/forum/sujets/${idSujetOuvert}/messages`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            "Authorization": "Bearer " + token
        },
        body: JSON.stringify(nouveauMessage)
    });

    await afficherResultat(reponse);
    document.getElementById("form-message").reset();
    chargerMessages();
});

//projets
async function chargerProjets() {
    const reponse = await fetch("/projets", {
        headers: { "Authorization": "Bearer " + token }
    });
    const div = document.getElementById("liste-projets");
    div.innerHTML = "";
    if (!reponse.ok) {
        div.innerHTML = `<p class ="text-muted">Back pas encore finalisé</p>`;
        return
    }
    const projet = await reponse.json();
    tousLesProjets = projet
    if (!projet || projet.length === 0) {
        div.innerHTML = `<p class="text-muted">Aucun projet pour l'instant.</p>`;
        return;
    }

    projet.forEach(p => {
        let badge = ""
        if (p.mis_en_avant) {
            badge = `<span class="badge bg-warning text-dark">Mis en avant</span>`;
        }
                div.innerHTML += `
    <div class="card mb-3">
        <div class="card-body">
            <h5 class="card-title">${p.titre} ${badge}</h5>
            <p class="card-text">${p.description}</p>
            <div class="progress mb-2">
                <div class="progress-bar" style="width: ${p.avancement}%">${p.avancement} %</div>
            </div>
            <button onclick="preparerModificationProjet(${p.ID})" class="btn btn-warning btn-sm">Modifier</button>
            <button onclick="supprimerProjet(${p.ID})" class="btn btn-danger btn-sm">Supprimer</button>
        </div>
    </div>`;

    });
}

async function supprimerProjet(id) {
    if (!confirm("Voulez-vous vraiment supprimer ce projet ?")) {
        return;
    }
    await fetch(`/projets/${id}`, {
        method: "DELETE",
        headers: { "Authorization": "Bearer " + token }
    });
    chargerProjets();
}


let tousLesProjets = [];
let idProjetEnModification = null;

function preparerModificationProjet(id) {
    const projet = tousLesProjets.find(p => p.ID === id);
    idProjetEnModification = id;
    document.getElementById("projet-titre").value = projet.titre;
    document.getElementById("projet-description").value = projet.description;
    document.getElementById("projet-avancement").value = projet.avancement;
    document.getElementById("projet-avant").checked = projet.mis_en_avant;
    document.getElementById("btn-annuler-projet").classList.remove("d-none");
    document.getElementById("btn-projet").classList.add("d-none");
}


document.getElementById("form-projet").addEventListener("submit", async function (e) {
    e.preventDefault();

    const nouveauProjet = {
        titre: document.getElementById("projet-titre").value,
        description: document.getElementById("projet-description").value,
        avancement: parseFloat(document.getElementById("projet-avancement").value),
        mis_en_avant: document.getElementById("projet-avant").checked
    };

    let reponse;
    if (idProjetEnModification === null) {
        reponse = await fetch("/projets", {
            method: "POST",
            headers: {
                "Content-Type": "application/json",
                "Authorization": "Bearer " + token
            },
            body: JSON.stringify(nouveauProjet)
        });
    } else {
        reponse = await fetch(`/projets/${idProjetEnModification}`, {
            method: "PUT",
            headers: {
                "Content-Type": "application/json",
                "Authorization": "Bearer " + token
            },
            body: JSON.stringify(nouveauProjet)
        });
        idProjetEnModification = null;
    }

    await afficherResultat(reponse);
    document.getElementById("form-projet").reset();
    chargerProjets();
});

//actualité 


async function chargerActualites() {
    const reponse = await fetch("/actualites");
    const div = document.getElementById("liste-actualites");
    div.innerHTML = "";

    if (reponse.status === 404) {
        div.innerHTML = `<p class="text-muted">Back pas encore finalisé</p>`;
        return
    }

    const actualité = await reponse.json();
    if (!actualité || actualité.length === 0) {
        div.innerHTML = `<p class="text-muted">Aucune actualité pour l'instant.</p>`;
        return
    }
    actualité.forEach(a => {
        const date = new Date(a.CreatedAt).toLocaleDateString("fr-FR")
        div.innerHTML += `
            <div class="card mb-3">
                <div class="card-body">
                    <h5 class="card-title">${a.titre}</h5>
                    <p class="card-text text-muted">Publiée le ${date}</p>
                    <p class="card-text">${a.contenu}</p>
                </div>
            </div>`;
    });

}



//factures

async function chargerFactures() {
    const reponse = await fetch("/factures", {
        headers: { "Authorization": "Bearer " + token }
    });
    const tbody = document.getElementById("tableau-factures");
    tbody.innerHTML = "";
    if (!reponse.ok) {
        tbody.innerHTML = `<tr><td colspan="5" class="text-muted">Back pas encore finalisé</td></tr>`;
        return
    }
    const facture = await reponse.json();
    if (!facture || facture.length === 0) {
        tbody.innerHTML = `<tr><td colspan="5" class="text-muted">Aucune facture pour l'instant.</td></tr>`;
        return;
    }
    facture.forEach(f => {
        const date = new Date(f.CreatedAt).toLocaleDateString("fr-FR")
        const ligne = `
            <tr>
                <td>${f.ID}</td>
                <td>${date}</td>
                <td>${f.description}</td>
                <td>${f.montant} € </td>
                <td><button onclick="telechargerFacture(${f.ID})" class="btn btn-primary btn-sm">PDF</button></td>
            </tr>
        `;
        tbody.innerHTML += ligne;
    });

}

async function telechargerFacture(id) {
    const reponse = await fetch(`/factures/${id}/pdf`, {
        headers: { "Authorization": "Bearer " + token }
    });

    if (!reponse.ok) {
        await afficherResultat(reponse);
        return;
    }

    const fichier = await reponse.blob();
    const lien = document.createElement("a");
    lien.href = URL.createObjectURL(fichier);
    lien.download = "facture-" + id + ".pdf";
    lien.click();
}

async function chargerNotifications() {
    const reponse = await fetch("/notifications", {
        headers: { "Authorization": "Bearer " + token }
    });
    const notifications = await reponse.json();
    const div = document.getElementById("liste-notifications");
    div.innerHTML = "";

    if (!notifications || notifications.length === 0) {
        div.innerHTML = `<p class ="text-muted">Aucune notif pour l'instant.</p>`;
        return;
    }
    notifications.forEach(n => {
        let bouton = "";
        if (!n.lue) {
            bouton = `<button onclick="marquerLue(${n.ID})" class="btn btn-outline-dark btn-sm">Marquer comme lue</button>`;
        }

        div.innerHTML += `
        <div class="card mb-3">
            <div class="card-body">
                <h5 class="card-title ${n.lue ? "" : "fw-bold"}">${n.titre}</h5>
                <p class="card-text">${n.message}</p>
                ${bouton}
            </div>
        </div>`;
    });


}

async function marquerLue(id) {
    await fetch(`/notifications/${id}/lu`, {
        method: "PUT",
        headers: { "Authorization": "Bearer " + token }
    });
    chargerNotifications();
}
