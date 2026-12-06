// Sélecteur de langue construit à partir des fichiers xx.json présents dans static/
async function chargerLangues() {
    const conteneur = document.getElementById("selecteur-langues");
    if (!conteneur) return;

    let langues = [];
    try {
        const reponse = await fetch("/langues");
        langues = await reponse.json();
    } catch (e) {
        return;
    }

    conteneur.innerHTML = "";
    langues.forEach(langue => {
        const bouton = document.createElement("button");
        bouton.className = "btn btn-sm btn-outline-dark me-1";
        bouton.textContent = langue.toUpperCase();
        bouton.onclick = () => appliquerLangue(langue);
        conteneur.appendChild(bouton);
    });

    const sauvegardee = localStorage.getItem("langue");
    if (sauvegardee && langues.includes(sauvegardee)) {
        appliquerLangue(sauvegardee);
    }
}

async function appliquerLangue(langue) {
    const reponse = await fetch(`/static/${langue}.json`);
    if (!reponse.ok) return;
    const textes = await reponse.json();

    document.querySelectorAll("[data-i18n]").forEach(element => {
        const cle = element.getAttribute("data-i18n");
        if (textes[cle]) element.textContent = textes[cle];
    });
    document.querySelectorAll("[data-i18n-placeholder]").forEach(element => {
        const cle = element.getAttribute("data-i18n-placeholder");
        if (textes[cle]) element.placeholder = textes[cle];
    });

    localStorage.setItem("langue", langue);
}

chargerLangues();