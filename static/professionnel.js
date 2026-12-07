const token = localStorage.getItem("token");
const role = localStorage.getItem("role");

if (!token || role !== "professionnel") {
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
    document.querySelectorAll("main section").forEach(section => {
        section.classList.add("d-none");
    });

    document.getElementById("section-" + nom).classList.remove("d-none");

    if (nom === "catalogue") chargerCatalogue();
    if (nom === "annonces") chargerAnnonces();
    if (nom === "conteneurs") chargerConteneurs();
    if (nom === "profil") chargerProfil();
    if (nom === "mes-recuperations") chargerMesDemandes();
    if (nom === "projets") chargerProjets();
    if (nom === "abonnement") chargerAbonnement();
    if (nom === "factures") chargerFactures();
    if (nom === "mes-demandes-annonces") chargerMesDemandesAnnonces();
    if (nom === "notifications") chargerNotifications()
    if (nom === "communaute") chargerCommunaute()
    if (nom === "tableau-bord") chargerTableauBord()
}


document.querySelectorAll("[data-section]").forEach(bouton => {
    bouton.addEventListener("click", () => afficherSection(bouton.dataset.section));
});

//Deconnexion
document.getElementById("btn-logout").addEventListener("click", () => {
    localStorage.removeItem("token");
    localStorage.removeItem("role");
    window.location.href = "/";
});

//catalogue

let mesDemandesAnnonces = [];
let toutLeCatalogue = [];

async function chargerCatalogue() {
    const reponse = await fetch("/catalogue");
    toutLeCatalogue = await reponse.json();
    if (!toutLeCatalogue) {
        toutLeCatalogue = []
    }

    const reponseDemandes = await fetch("/professionnel/mes-demandes-annonces", {
        headers: { "Authorization": "Bearer " + token }
    });
    mesDemandesAnnonces = await reponseDemandes.json();
    if (!mesDemandesAnnonces) {
        mesDemandesAnnonces = []
    }

    afficherCatalogue();
}

function afficherCatalogue() {
    const tbody = document.getElementById("tableau-catalogue")
    tbody.innerHTML = "";
    const recherche = document.getElementById("recherche-catalogue").value.toLowerCase();
    const categorie = document.getElementById("filtre-categorie").value;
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
        //deja demande ?
        const demande = mesDemandesAnnonces.find(d => d.annonce_id === u.ID && d.statut !== "REFUSEE");
        let action = `
            <button onclick="demanderAnnonce(${u.ID})" class="btn btn-primary btn-sm">
                Demander cet objet
            </button>`;
        if (demande) {
            action = `<span class="badge bg-secondary">Demande envoyée</span>`;
        }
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


}

document.getElementById("recherche-catalogue").addEventListener("input", afficherCatalogue)
document.getElementById("filtre-categorie").addEventListener("change", afficherCatalogue)




async function demanderAnnonce(id) {
    if (!confirm("Avez-vous un intérêt pour cette annonce?")) {
        return;
    }

    const reponse = await fetch("/professionnel/demandes-annonces", {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            "Authorization": "Bearer " + token
        },
        body: JSON.stringify({
            annonce_id: id
        })
    });
    await afficherResultat(reponse);
    chargerCatalogue();
}


async function chargerMesDemandesAnnonces() {
    const reponse = await fetch("/professionnel/mes-demandes-annonces", {
        headers: {
            "Authorization": "Bearer " + token
        }
    });

    const demandes = await reponse.json();

    const div = document.getElementById("mes-demandes-annonces");
    div.innerHTML = "";

    if (!demandes || demandes.length === 0) {
        div.innerHTML = `<p class="text-muted">Vous n'avez envoyé aucune demande.</p>`;
        return;
    }

    demandes.forEach(d => {
        let statut = "En attente";
        if (d.statut === "ACCEPTEE") statut = "Acceptée";
        if (d.statut === "REFUSEE") statut = "Refusée";

        //le bouton payer apparait seulement si acceptee et vente
        let action = "";
        if (d.statut === "ACCEPTEE" && d.nature_annonce === "VENTE") {
            if (d.paye) {
                action = `<span class="badge bg-success">Payé</span>`;
            } else {
                action = `
                    <p class="mb-1">Prix : ${d.prix_vente.toFixed(2)} €</p>
                    <p class="mb-1">Commission UpcycleConnect : ${d.commission.toFixed(2)} €</p>
                    <p><strong>Total : ${d.total.toFixed(2)} €</strong></p>
                    <button onclick="payerAnnonce(${d.annonce_id})" class="btn btn-success btn-sm">Payer ${d.total.toFixed(2)} €</button>`;
            }
        } else if (d.statut === "ACCEPTEE") {
            action = `<span class="text-success">Don : rien à payer</span>`;
        }

        div.innerHTML += `
            <div class="card mb-3">
                <div class="card-body">
                    <h5>${d.titre}</h5>
                    <p>Statut : <strong>${statut}</strong></p>
                    ${action}
                </div>
            </div>
        `;
    });


}


async function payerAnnonce(id) {
    if (!confirm("Procéder au paiement ?")) {
        return;
    }
    const reponse = await fetch(`/paiement/ANNONCE/${id}`, {
        method: "POST",
        headers: { "Authorization": "Bearer " + token }
    });
    if (reponse.ok) {
        const data = await reponse.json();
        window.location.href = data.url;
    } else {
        await afficherResultat(reponse);
    }
}

async function sponsoriserProjet(id) {
    if (!confirm("Voulez-vous sponsoriser ce projet ?")) {
        return;
    }
    const reponse = await fetch(`/paiement/PUBLICITE/${id}`, {
        method: "POST",
        headers: { "Authorization": "Bearer " + token }
    });
    if (reponse.ok) {
        const data = await reponse.json();
        window.location.href = data.url;
    } else {
        await afficherResultat(reponse);
    }
}


//annonce
async function chargerAnnonces() {
    const reponse = await fetch("/mesannonces", {
        headers: { "Authorization": "Bearer " + token }
    });
    const annonce = await reponse.json();
    const tbody = document.getElementById("tableau-annonces");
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


document.getElementById("form-annonce").addEventListener("submit", async function (e) {
    e.preventDefault();

    const nouvelAnnonce = {
        titre: document.getElementById("annonce-titre").value,
        description: document.getElementById("annonce-description").value,
        type_annonce: document.getElementById("annonce-type").value,
        nature_annonce: document.getElementById("annonce-nature").value,
        prix_vente: parseFloat(document.getElementById("annonce-prix").value)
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
    document.getElementById("form-annonce").reset();
    champPrix.disabled = false
    chargerAnnonces();
});

//conteneur

async function chargerConteneurs() {
    const reponse = await fetch("/depotmesconteneurs", {
        headers: { "Authorization": "Bearer " + token }
    });
    const depots = await reponse.json();
    const tableau = document.getElementById("tableau-conteneurs");
    tableau.innerHTML = "";

    if (!depots || depots.length === 0) {
        tableau.innerHTML = "<tr><td colspan='6'>Aucun dépôt pour le moment.</td></tr>";
        return;
    }

    depots.forEach(d => {
        let codeBarres = "En attente";
        let codeOuverture = "En attente";
        let justificatif = "-";
        if (d.statut === "VALIDE") {
            codeBarres = d.code_barres;
            codeOuverture = d.code_ouverture;
            justificatif = `<button onclick="telechargerPDF(${d.ID})" class="btn btn-primary btn-sm">PDF</button>`;
        }
        tableau.innerHTML += `
            <tr>
                <td>${d.titre}</td>
                <td>${d.description}</td>
                <td>${d.statut}</td>
                <td>${codeBarres}</td>
                <td>${codeOuverture}</td>
                <td>${justificatif}</td>
            </tr>`;
    });
}

document.getElementById("actualiser-catalogue").addEventListener("click", chargerCatalogue);
document.getElementById("actualiser-conteneurs").addEventListener("click", chargerConteneurs);


//profil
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

//demandes
async function chargerMesDemandes() {
    const reponse = await fetch("/professionnel/mes-demandes", {
        headers: { "Authorization": "Bearer " + token }
    });
    const demandes = await reponse.json();
    const div = document.getElementById("liste-mes-demandes");
    div.innerHTML = "";

    if (!demandes || demandes.length === 0) {
        div.innerHTML = `<p class="text-muted">Aucune demande pour l'instant.</p>`;
        return;
    }

    demandes.forEach(d => {
        let contenu = "";
        if (d.statut === "ACCEPTEE") {
            contenu = `
                <p class="card-text">Code d'ouverture : <strong>${d.code_ouverture}</strong></p>
                <input type="text" id="scan-${d.ID}" class="form-control mb-2" style="max-width:300px" placeholder="Scanner le code-barres de l'objet">
                <button onclick="confirmerRecuperation(${d.ID})" class="btn btn-success btn-sm">Confirmer la récupération</button>
            `;
        } else if (d.statut === "TERMINEE") {
            contenu = `<p class="text-success">Objet récupéré ✓</p>`;
        } else if (d.statut === "REFUSEE") {
            contenu = `<p class="text-danger">Demande refusée.</p>`;
        } else {
            contenu = `<p class="text-muted">En attente de réponse du particulier.</p>`;
        }

        div.innerHTML += `
        <div class="card mb-3">
            <div class="card-body">
                <h5 class="card-title">${d.titre}</h5>
                <p class="card-text">Statut : ${d.statut}</p>
                ${contenu}
            </div>
        </div>`;
    });
}

async function confirmerRecuperation(id) {
    const code = document.getElementById("scan-" + id).value;
    const reponse = await fetch(`/professionnel/demandes/${id}/recuperer`, {
        method: "PUT",
        headers: {
            "Content-Type": "application/json",
            "Authorization": "Bearer " + token
        },
        body: JSON.stringify({ code_barres: code })
    });
    if (reponse.ok) {
        alert("Récupération confirmée");
    } else {
        const data = await reponse.json();
        alert(data.erreur);
    }
    chargerMesDemandes();
}

const natureAnnonce = document.getElementById("annonce-nature");
const champPrix = document.getElementById("annonce-prix");

natureAnnonce.addEventListener("change", function () {
    if (natureAnnonce.value === "DON") {
        champPrix.value = 0;
        champPrix.disabled = true;
    } else {
        champPrix.value = "";
        champPrix.disabled = false;
    }
});


//projets
async function chargerProjets() {
    const reponse = await fetch("/projets", {
        headers: { "Authorization": "Bearer " + token }
    });
    const div = document.getElementById("liste-projets");
    div.innerHTML = "";
    if (!reponse.ok) {
        div.innerHTML = `<p class ="text-muted">Impossible de charger vos projets</p>`;
        return
    }
    const projet = await reponse.json();
    tousLesProjets = projet
    if (!projet || projet.length === 0) {
        div.innerHTML = `<p class="text-muted">Aucun projet pour l'instant.</p>`;
        return;
    }

    const aujourdhui = new Date().toISOString().slice(0, 10)

    projet.forEach(p => {
        let badge = ""
        if (p.mis_en_avant) {
            badge = `<span class="badge bg-warning text-dark">Mis en avant</span>`;
        }
        if (p.sponsorise && p.sponsorise_jusquau >= aujourdhui) {
            badge += `<span class="badge bg-success ">Sponsorise jusqu'au ${p.sponsorise_jusquau} </span>`;
        }
        div.innerHTML += `
    <div class="card mb-3">
        <div class="card-body">
            <h5 class="card-title">${p.titre} ${badge}</h5>
            <p class="card-text">${p.description}</p>
            <div class="progress mb-2">
                <div class="progress-bar" style="width: ${p.avancement}%">${p.avancement} %</div>
            </div>
        </div>
        <button onclick="preparerModificationProjet(${p.ID})" class="btn btn-warning btn-sm">Modifier</button>
        <button onclick="sponsoriserProjet(${p.ID})" class="btn btn-success btn-sm">Sponsoriser</button>
    </div>`;

    });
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

// abonnement

async function chargerAbonnement() {
    const reponse = await fetch("/abonnement", {
        headers: { "Authorization": "Bearer " + token }
    });
    const div = document.getElementById("mon-abonnement");
    div.innerHTML = "";

    if (!reponse.ok) {
        div.innerHTML = `<p class="text-muted">Bientôt disponible.</p>`;
        return;
    }

    const abonnement = await reponse.json();
    if (!abonnement || !abonnement.formule) {
        div.innerHTML = `<p class="text-muted">Aucun abonnement pour l'instant.</p>`;
        return;
    }

    div.innerHTML = `
        <div class="card" style="max-width:500px">
            <div class="card-body">
                <h5 class="card-title">Formule actuelle : ${abonnement.formule}</h5>
                <p class="card-text">Début : ${abonnement.date_debut}</p>
                <p class="card-text">Fin : ${abonnement.date_fin}</p>
                <button onclick="resilierAbonnement()" class="btn btn-outline-danger btn-sm">Résilier</button>
            </div>
        </div>`;
}

async function choisirFormule(formule) {
    // formules payantes : paiement Stripe (les codes 1 et 2 correspondent à ceux du serveur)
    const codes = { PRO: 1, PREMIUM: 2 };
    if (codes[formule]) {
        if (!confirm("Souscrire à la formule " + formule + " ?")) {
            return;
        }
        const reponsePaiement = await fetch(`/paiement/ABONNEMENT/${codes[formule]}`, {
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
    const reponse = await fetch(`/abonnement`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            "Authorization": "Bearer " + token
        },
        body: JSON.stringify({ formule: formule })
    });

    await afficherResultat(reponse)
    chargerAbonnement();
}

async function resilierAbonnement() {
    if (!confirm("Voulez-vous vraiment resilier cet abonnement ?")) {
        return;
    }
    await fetch(`/abonnement`, {
        method: "DELETE",
        headers: { "Authorization": "Bearer " + token }
    });
    chargerAbonnement();
}

//factures

async function chargerFactures() {
    const reponse = await fetch("/factures", {
        headers: { "Authorization": "Bearer " + token }
    });
    const tbody = document.getElementById("tableau-factures");
    tbody.innerHTML = "";
    if (!reponse.ok) {
        tbody.innerHTML = `<tr><td colspan="5" class="text-muted">Bientôt disponible.</td></tr>`;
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
                <td><button onclick="telechargerFacture(${f.ID})">Télécharger la facture</button></td>
            </tr>
        `;
        tbody.innerHTML += ligne;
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
} async function chargerNotifications() {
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

// neutralise les caractères HTML d'un texte écrit par un autre utilisateur
function echapper(texte) {
    const d = document.createElement("div");
    d.textContent = texte;
    return d.innerHTML;
}

async function chargerCommunaute() {
    const reponse = await fetch("/projets/en-avant", {
        headers: { "Authorization": "Bearer " + token }
    });
    const div = document.getElementById("liste-communaute");
    div.innerHTML = "";
    if (!reponse.ok) {
        div.innerHTML = `<p class="text-muted">Impossible de charger les projets.</p>`;
        return;
    }
    const liste = await reponse.json();
    if (!liste || liste.length === 0) {
        div.innerHTML = `<p class="text-muted">Aucun projet mis en avant pour le moment.</p>`;
        return;
    }
    liste.forEach(p => {
        const badge = p.sponsorise ? `<span class="badge bg-success">Sponsorisé</span>` : "";
        div.innerHTML += `
    <div class="card mb-3">
        <div class="card-body">
            <h5 class="card-title">${echapper(p.titre)} ${badge}</h5>
            <h6 class="card-subtitle mb-2 text-muted">par ${echapper(p.auteur)}</h6>
            <p class="card-text">${echapper(p.description)}</p>
            <div class="progress">
                <div class="progress-bar" style="width: ${p.avancement}%">${p.avancement} %</div>
            </div>
        </div>
    </div>`;
    });
}

async function chargerTableauBord() {
    const reponse = await fetch("/tableau-bord", {
        headers: { "Authorization": "Bearer " + token }
    });
    const div = document.getElementById("contenu-tableau-bord");
    div.innerHTML = "";

    if (reponse.status === 403) {
        div.innerHTML = `<p class="text-muted">Le tableau de bord est réservé à la formule Premium. Choisissez-la dans l'onglet Abonnement.</p>`;
        return;
    }
    if (!reponse.ok) {
        div.innerHTML = `<p class="text-muted">Impossible de charger le tableau de bord.</p>`;
        return;
    }

    const t = await reponse.json();
    const carte = (titre, valeur) => `
        <div class="col-md-4 mb-3">
            <div class="card text-center">
                <div class="card-body">
                    <h6 class="text-muted">${titre}</h6>
                    <h4>${valeur}</h4>
                </div>
            </div>
        </div>`;

    div.innerHTML =
        carte("Projets", t.nombre_projets) +
        carte("Avancement moyen", t.avancement_moyen.toFixed(0) + " %") +
        carte("Projets mis en avant", t.projet_mis_en_avant) +
        carte("Campagnes de publicité actives", t.projets_sponsorises) +
        carte("Total dépensé", t.total_depense.toFixed(2) + " €") +
        carte("Objets récupérés", t.objets_recuperes);
}