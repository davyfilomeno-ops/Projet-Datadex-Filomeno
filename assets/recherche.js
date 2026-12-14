const formulaireRecherche = document.querySelector("#search-form");
const champRecherche = document.querySelector("#search-input");
const sectionResultats = document.querySelector("#resultats-recherche");
const messageRecherche = document.querySelector("#search-message");
const grilleResultats = document.querySelector("#search-results-grid");
const boutonFermer = document.querySelector("#search-results-close");
const boutonRecherche = formulaireRecherche.querySelector("button[type='submit']");

const URL_RECHERCHE = "/api/lancements/recherche";

function texteOuInconnu(valeur, valeurParDefaut = "Non renseigné") {
    return typeof valeur === "string" && valeur.trim() !== ""
        ? valeur.trim()
        : valeurParDefaut;
}

function formaterDate(dateBrute) {
    const date = new Date(dateBrute);

    if (Number.isNaN(date.getTime())) {
        return "Date inconnue";
    }

    return new Intl.DateTimeFormat("fr-FR", {
        day: "2-digit",
        month: "short",
        year: "numeric",
    }).format(date);
}

function ajouterTexte(parent, balise, classe, texte) {
    const element = document.createElement(balise);
    element.className = classe;
    element.textContent = texte;
    parent.append(element);
    return element;
}

function creerDetail(titre, valeur) {
    const conteneur = document.createElement("div");
    ajouterTexte(conteneur, "small", "", titre);
    ajouterTexte(conteneur, "strong", "", valeur);
    return conteneur;
}

function creerCarte(lancement) {
    const carte = document.createElement("article");
    carte.className = "search-card";

    const meta = document.createElement("div");
    meta.className = "search-card__meta";
    ajouterTexte(meta, "span", "", texteOuInconnu(lancement.statut?.nom, "Statut inconnu"));
    ajouterTexte(meta, "span", "", formaterDate(lancement.datePrevueUtc));

    ajouterTexte(carte, "h3", "", texteOuInconnu(lancement.nom, "Lancement sans nom"));
    ajouterTexte(
        carte,
        "p",
        "search-card__rocket",
        texteOuInconnu(lancement.fusee, "Fusée non renseignée"),
    );

    const details = document.createElement("div");
    details.className = "search-card__footer";
    details.append(
        creerDetail("Opérateur", texteOuInconnu(lancement.operateur)),
        creerDetail("Lieu", texteOuInconnu(lancement.lieu?.base)),
    );

    carte.prepend(meta);
    carte.append(details);
    return carte;
}

function afficherErreur(message) {
    grilleResultats.replaceChildren();
    messageRecherche.textContent = message;
}

async function rechercherLancements(terme) {
    const parametres = new URLSearchParams({ q: terme });

    const reponse = await fetch(`${URL_RECHERCHE}?${parametres.toString()}`, {
        headers: { Accept: "application/json" },
    });

    if (!reponse.ok) {
        const erreur = await reponse.json().catch(() => ({}));
        throw new Error(erreur.error || `Réponse du serveur ${reponse.status}`);
    }

    return reponse.json();
}

formulaireRecherche.addEventListener("submit", async (evenement) => {
    evenement.preventDefault();

    const terme = champRecherche.value.trim();
    if (terme.length < 2) {
        champRecherche.setCustomValidity("Saisis au moins deux caractères.");
        champRecherche.reportValidity();
        return;
    }

    champRecherche.setCustomValidity("");
    sectionResultats.hidden = false;
    grilleResultats.replaceChildren();
    messageRecherche.textContent = `Recherche de « ${terme} » en cours…`;
    boutonRecherche.disabled = true;
    sectionResultats.scrollIntoView({ behavior: "smooth", block: "start" });

    try {
        const donnees = await rechercherLancements(terme);
        const lancements = Array.isArray(donnees.results) ? donnees.results : [];

        if (lancements.length === 0) {
            afficherErreur(`Aucun lancement trouvé pour « ${terme} ».`);
            return;
        }

        const total = Number.isInteger(donnees.count) ? donnees.count : lancements.length;
        messageRecherche.textContent = `${total} résultat${total > 1 ? "s" : ""} trouvé${total > 1 ? "s" : ""} pour « ${terme} ». Les 6 premiers sont affichés.`;
        grilleResultats.replaceChildren(...lancements.map(creerCarte));
    } catch (erreur) {
        console.error(erreur);
        afficherErreur("La recherche est momentanément indisponible. Réessaie dans quelques instants.");
    } finally {
        boutonRecherche.disabled = false;
    }
});

champRecherche.addEventListener("input", () => champRecherche.setCustomValidity(""));

boutonFermer.addEventListener("click", () => {
    sectionResultats.hidden = true;
    grilleResultats.replaceChildren();
    messageRecherche.textContent = "";
    champRecherche.focus();
});
