const copy = {
  es: {
    eyebrow: "UN JUEGO PARA COMPARTIR",
    subtitle: "Una frase nueva para todo el grupo.",
    languageLabel: "Idioma de este teléfono",
    categoryLabel: "Situación",
    allCategories: "Todas las situaciones",
    spiceLabel: "Picante máximo del grupo",
    groupNote: "La frase y el picante máximo se comparten entre teléfonos. El idioma se elige en cada teléfono. Acuerden el nivel antes de subirlo.",
    drawButton: "Sacar otra frase",
    footer: "Hecho para jugar en persona.",
    noRepeat: "Sin repetir hasta agotar el filtro.",
    connected: "En línea",
    connecting: "Conectando…",
    offline: "Sin conexión",
    drawing: "Buscando frase…",
    noMatch: "No hay frases con esa situación y ese nivel. Elige otra combinación.",
    drawFailed: "No se pudo sacar la frase. Inténtalo otra vez.",
    initialPhrase: "Cargando una frase…"
  },
  en: {
    eyebrow: "A GAME TO PLAY TOGETHER",
    subtitle: "A fresh prompt for everyone.",
    languageLabel: "Language on this phone",
    categoryLabel: "Situation",
    allCategories: "All situations",
    spiceLabel: "Group spice limit",
    groupNote: "The prompt and spice limit are shared across phones. Each phone can choose its own language. Agree on a level before raising it.",
    drawButton: "Draw another prompt",
    footer: "Made for playing together in person.",
    noRepeat: "No repeats until the filter runs out.",
    connected: "Connected",
    connecting: "Connecting…",
    offline: "Offline",
    drawing: "Finding a prompt…",
    noMatch: "No prompts match that situation and level. Choose another combination.",
    drawFailed: "Could not draw a prompt. Please try again.",
    initialPhrase: "Loading a prompt…"
  },
  fr: {
    eyebrow: "UN JEU À PARTAGER",
    subtitle: "Une nouvelle phrase pour tout le groupe.",
    languageLabel: "Langue de ce téléphone",
    categoryLabel: "Situation",
    allCategories: "Toutes les situations",
    spiceLabel: "Niveau maximum du groupe",
    groupNote: "La phrase et le niveau maximum sont partagés entre les téléphones. Chaque téléphone peut choisir sa langue. Mettez-vous d’accord avant d’augmenter le niveau.",
    drawButton: "Tirer une autre phrase",
    footer: "Un jeu à vivre ensemble, en personne.",
    noRepeat: "Pas de répétition avant épuisement du filtre.",
    connected: "Connecté",
    connecting: "Connexion…",
    offline: "Hors ligne",
    drawing: "Recherche d’une phrase…",
    noMatch: "Aucune phrase ne correspond à cette situation et à ce niveau. Choisissez une autre combinaison.",
    drawFailed: "Impossible de tirer une phrase. Réessayez.",
    initialPhrase: "Chargement d’une phrase…"
  }
};

const languageSelect = document.querySelector("#language");
const categorySelect = document.querySelector("#category");
const maxSpiceSelect = document.querySelector("#max-spice");
const drawButton = document.querySelector("#draw");
const phraseText = document.querySelector("#phrase");
const phraseCategory = document.querySelector("#phrase-category");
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
  phraseText.textContent = currentState
    ? translated(currentState.currentPhrase.text)
    : strings.initialPhrase;
  if (currentState && catalog) {
    const category = catalog.categories.find((item) => item.id === currentState.currentPhrase.category);
    const level = catalog.spiceLevels.find((item) => item.value === currentState.currentPhrase.spiceLevel);
    phraseCategory.textContent = translated(category?.labels) || currentState.currentPhrase.category;
    phraseSpice.textContent = translated(level?.labels) || "";
    phraseSpice.dataset.level = String(currentState.currentPhrase.spiceLevel);
  }
}

function populateFilters() {
  const strings = copy[language] || copy.es;
  const selectedCategory = currentState?.category || catalog.defaultCategory;
  const selectedSpice = String(currentState?.maxSpice ?? catalog.defaultMaxSpice);

  categorySelect.replaceChildren();
  const all = document.createElement("option");
  all.value = "all";
  all.textContent = strings.allCategories;
  categorySelect.append(all);
  for (const item of catalog.categories) {
    const option = document.createElement("option");
    option.value = item.id;
    option.textContent = translated(item.labels);
    categorySelect.append(option);
  }
  categorySelect.value = selectedCategory;

  maxSpiceSelect.replaceChildren();
  for (const item of catalog.spiceLevels) {
    const option = document.createElement("option");
    option.value = String(item.value);
    option.textContent = translated(item.labels);
    maxSpiceSelect.append(option);
  }
  maxSpiceSelect.value = selectedSpice;
}

function renderState(nextState) {
  currentState = nextState;
  populateFilters();
  applyCopy();
  drawButton.disabled = false;
  feedback.textContent = "";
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
    populateFilters();
    renderState(loadedState);
    setConnection("online", copy[language].connected);
  } catch {
    setConnection("offline", copy[language]?.offline || copy.es.offline);
    feedback.textContent = copy[language]?.drawFailed || copy.es.drawFailed;
  }
}

async function draw() {
  drawButton.disabled = true;
  feedback.textContent = "";
  setConnection("online", copy[language].drawing);
  try {
    const nextState = await requestJSON("/api/v1/draw", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        category: categorySelect.value,
        maxSpice: Number(maxSpiceSelect.value)
      })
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
  populateFilters();
  applyCopy();
  if (connection.classList.contains("is-online")) setConnection("online", copy[language].connected);
});
drawButton.addEventListener("click", draw);

document.documentElement.lang = language;
setConnection("connecting", copy[language]?.connecting || copy.es.connecting);
load();
window.setInterval(refreshState, 1800);
