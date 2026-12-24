const copy = {
  es: {
    eyebrow: "UN JUEGO PARA COMPARTIR",
    subtitle: "Una frase nueva para todo el grupo.",
    languageLabel: "Idioma de este teléfono",
    spiceLabel: "Picante máximo del grupo",
    groupNote: "La frase y el picante máximo se comparten entre teléfonos. El idioma se elige en cada teléfono. Acuerden el nivel antes de subirlo.",
    drawButton: "Sacar otra frase",
    banButton: "Reportar como baneada",
    confirmBan: "¿Marcar esta frase como baneada? Se ocultará del juego hasta que la revises.",
    banSuccess: "Frase marcada para revisión y oculta del juego.",
    staleBan: "La frase cambió en otro teléfono; no se marcó.",
    banFailed: "No se pudo banear la frase. Inténtalo otra vez.",
    noAvailable: "No quedan frases disponibles con este nivel.",
    footer: "Hecho para jugar en persona.",
    noRepeat: "Sin repetir hasta agotar las frases disponibles.",
    proposeLink: "Proponer una frase",
    connected: "En línea",
    connecting: "Conectando…",
    offline: "Sin conexión",
    drawing: "Buscando frase…",
    noMatch: "No hay frases disponibles con ese nivel. Elige un nivel más alto.",
    drawFailed: "No se pudo sacar la frase. Inténtalo otra vez.",
    initialPhrase: "Cargando una frase…"
  },
  en: {
    eyebrow: "A GAME TO PLAY TOGETHER",
    subtitle: "A fresh prompt for everyone.",
    languageLabel: "Language on this phone",
    spiceLabel: "Group spice limit",
    groupNote: "The prompt and spice limit are shared across phones. Each phone can choose its own language. Agree on a level before raising it.",
    drawButton: "Draw another prompt",
    banButton: "Report as banned",
    confirmBan: "Mark this prompt as banned? It will be hidden until you review it.",
    banSuccess: "Prompt flagged for review and hidden from the game.",
    staleBan: "The prompt changed on another phone; it was not flagged.",
    banFailed: "Could not ban the prompt. Please try again.",
    noAvailable: "No prompts remain at this level.",
    footer: "Made for playing together in person.",
    noRepeat: "No repeats until all available prompts have been used.",
    proposeLink: "Suggest a phrase",
    connected: "Connected",
    connecting: "Connecting…",
    offline: "Offline",
    drawing: "Finding a prompt…",
    noMatch: "No prompts are available at that level. Choose a higher level.",
    drawFailed: "Could not draw a prompt. Please try again.",
    initialPhrase: "Loading a prompt…"
  },
  fr: {
    eyebrow: "UN JEU À PARTAGER",
    subtitle: "Une nouvelle phrase pour tout le groupe.",
    languageLabel: "Langue de ce téléphone",
    spiceLabel: "Niveau maximum du groupe",
    groupNote: "La phrase et le niveau maximum sont partagés entre les téléphones. Chaque téléphone peut choisir sa langue. Mettez-vous d’accord avant d’augmenter le niveau.",
    drawButton: "Tirer une autre phrase",
    banButton: "Signaler comme bannie",
    confirmBan: "Marquer cette phrase comme bannie ? Elle sera masquée jusqu’à votre révision.",
    banSuccess: "Phrase signalée pour révision et masquée du jeu.",
    staleBan: "La phrase a changé sur un autre téléphone ; elle n’a pas été signalée.",
    banFailed: "Impossible de bannir la phrase. Réessayez.",
    noAvailable: "Il ne reste aucune phrase à ce niveau.",
    footer: "Un jeu à vivre ensemble, en personne.",
    noRepeat: "Pas de répétition avant d’avoir parcouru toutes les phrases disponibles.",
    proposeLink: "Proposer une phrase",
    connected: "Connecté",
    connecting: "Connexion…",
    offline: "Hors ligne",
    drawing: "Recherche d’une phrase…",
    noMatch: "Aucune phrase n’est disponible à ce niveau. Choisissez un niveau supérieur.",
    drawFailed: "Impossible de tirer une phrase. Réessayez.",
    initialPhrase: "Chargement d’une phrase…"
  }
};

const languageSelect = document.querySelector("#language");
const maxSpiceSelect = document.querySelector("#max-spice");
const drawButton = document.querySelector("#draw");
const banButton = document.querySelector("#ban");
const phraseText = document.querySelector("#phrase");
const phraseSpice = document.querySelector("#phrase-spice");
const connection = document.querySelector("#connection");
const connectionText = document.querySelector("#connection-text");
const feedback = document.querySelector("#feedback");

let catalog;
let currentState;
let language = localStorage.getItem("yo-nunca-nunca-language") || "es";

function translated(values) {
  return values?.[language] || values?.es || "";
}

function setConnection(kind, message) {
  connection.classList.remove("is-online", "is-offline");
  if (kind === "online") connection.classList.add("is-online");
  if (kind === "offline") connection.classList.add("is-offline");
  connectionText.textContent = message;
}

function applyCopy() {
  const strings = copy[language] || copy.es;
  document.documentElement.lang = language;
  document.querySelectorAll("[data-i18n]").forEach((element) => {
    const key = element.dataset.i18n;
    if (strings[key]) element.textContent = strings[key];
  });
  const currentPhrase = currentState?.currentPhrase;
  if (!currentPhrase) {
    phraseText.textContent = currentState ? strings.noAvailable : strings.initialPhrase;
    phraseSpice.textContent = "";
    phraseSpice.hidden = true;
    return;
  }
  phraseText.textContent = translated(currentPhrase.text);
  phraseSpice.hidden = false;
  if (catalog) {
    const level = catalog.spiceLevels.find((item) => item.value === currentPhrase.spiceLevel);
    phraseSpice.textContent = translated(level?.labels) || "";
    phraseSpice.dataset.level = String(currentPhrase.spiceLevel);
  }
}

function populateSpiceLevels() {
  const selectedSpice = String(currentState?.maxSpice ?? catalog.defaultMaxSpice);
  maxSpiceSelect.replaceChildren();
  for (const level of catalog.spiceLevels) {
    const option = document.createElement("option");
    option.value = String(level.value);
    option.textContent = translated(level.labels);
    maxSpiceSelect.append(option);
  }
  maxSpiceSelect.value = selectedSpice;
}

function renderState(nextState) {
  currentState = nextState;
  populateSpiceLevels();
  applyCopy();
  drawButton.disabled = false;
  banButton.disabled = !nextState.currentPhrase;
  feedback.textContent = "";
  feedback.classList.remove("is-success");
}

async function requestJSON(path, options) {
  const response = await fetch(path, {
    cache: "no-store",
    ...options,
    headers: {
      "Accept": "application/json",
      ...(options?.headers || {})
    }
  });
  const payload = await response.json();
  if (!response.ok) {
    const error = new Error(payload.error || "request-failed");
    error.status = response.status;
    throw error;
  }
  return payload;
}

async function load() {
  try {
    const [loadedCatalog, loadedState] = await Promise.all([
      requestJSON("/api/v1/catalog"),
      requestJSON("/api/v1/state")
    ]);
    catalog = loadedCatalog;
    if (!["es", "en", "fr"].includes(language)) language = catalog.defaultLanguage;
    languageSelect.value = language;
    populateSpiceLevels();
    renderState(loadedState);
    setConnection("online", copy[language].connected);
  } catch {
    setConnection("offline", copy[language]?.offline || copy.es.offline);
    feedback.textContent = copy[language]?.drawFailed || copy.es.drawFailed;
  }
}

async function draw() {
  drawButton.disabled = true;
  banButton.disabled = true;
  feedback.textContent = "";
  feedback.classList.remove("is-success");
  setConnection("online", copy[language].drawing);
  try {
    const nextState = await requestJSON("/api/v1/draw", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ maxSpice: Number(maxSpiceSelect.value) })
    });
    renderState(nextState);
    setConnection("online", copy[language].connected);
  } catch (error) {
    feedback.textContent = error.message === "no-matching-phrases"
      ? copy[language].noMatch
      : copy[language].drawFailed;
    if (error instanceof TypeError) {
      setConnection("offline", copy[language].offline);
    } else {
      setConnection("online", copy[language].connected);
    }
    drawButton.disabled = false;
    banButton.disabled = !currentState?.currentPhrase;
  }
}

async function banCurrentPhrase() {
  if (!currentState?.currentPhrase || !window.confirm(copy[language].confirmBan)) return;
  const phraseID = currentState.currentPhrase.id;
  const revision = currentState.revision;
  banButton.disabled = true;
  drawButton.disabled = true;
  feedback.textContent = "";
  feedback.classList.remove("is-success");
  try {
    const nextState = await requestJSON("/api/v1/ban", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ phraseId: phraseID, revision })
    });
    renderState(nextState);
    feedback.textContent = copy[language].banSuccess;
    feedback.classList.add("is-success");
  } catch (error) {
    if (error.status === 409) {
      await refreshState();
      feedback.textContent = copy[language].staleBan;
    } else {
      feedback.textContent = copy[language].banFailed;
    }
    drawButton.disabled = false;
    banButton.disabled = !currentState?.currentPhrase;
  }
}

async function refreshState() {
  if (document.hidden || !catalog) return;
  try {
    const nextState = await requestJSON("/api/v1/state");
    if (!currentState || nextState.revision !== currentState.revision) renderState(nextState);
    setConnection("online", copy[language].connected);
  } catch {
    setConnection("offline", copy[language].offline);
  }
}

languageSelect.addEventListener("change", () => {
  language = languageSelect.value;
  localStorage.setItem("yo-nunca-nunca-language", language);
  populateSpiceLevels();
  applyCopy();
  if (connection.classList.contains("is-online")) setConnection("online", copy[language].connected);
});
drawButton.addEventListener("click", draw);
banButton.addEventListener("click", banCurrentPhrase);

document.documentElement.lang = language;
setConnection("connecting", copy[language]?.connecting || copy.es.connecting);
load();
window.setInterval(refreshState, 1800);
