const copy = {
  es: {
    backLink: "Volver al juego",
    eyebrow: "IDEA PARA EL MAZO",
    title: "Proponer una frase",
    description: "Una frase en un solo idioma alcanza.",
    pageLanguageLabel: "Idioma de esta página",
    phraseLanguageLabel: "Idioma de la frase",
    phraseLabel: "Tu frase",
    phrasePlaceholder: "Yo nunca nunca…",
    hint: "No hace falta traducirla ni ponerle picante. Quedará pendiente de revisión y no aparecerá en el juego todavía.",
    submitButton: "Enviar frase",
    saving: "Guardando…",
    saved: "Frase guardada para revisión. Todavía no aparecerá en el juego.",
    tooShort: "Escribe una frase de al menos 5 caracteres.",
    tooLong: "La frase supera el límite de 500 caracteres.",
    duplicate: "Esa frase ya está pendiente en ese idioma.",
    failed: "No se pudo guardar. Inténtalo de nuevo."
  },
  en: {
    backLink: "Back to the game",
    eyebrow: "AN IDEA FOR THE DECK",
    title: "Suggest a phrase",
    description: "One phrase in one language is enough.",
    pageLanguageLabel: "Page language",
    phraseLanguageLabel: "Phrase language",
    phraseLabel: "Your phrase",
    phrasePlaceholder: "Never have I ever…",
    hint: "No translation or spice level is needed. It will stay pending review and will not appear in the game yet.",
    submitButton: "Send phrase",
    saving: "Saving…",
    saved: "Phrase saved for review. It will not appear in the game yet.",
    tooShort: "Enter a phrase of at least 5 characters.",
    tooLong: "The phrase exceeds the 500-character limit.",
    duplicate: "That phrase is already pending in this language.",
    failed: "Could not save the phrase. Please try again."
  },
  fr: {
    backLink: "Retour au jeu",
    eyebrow: "UNE IDÉE POUR LE PAQUET",
    title: "Proposer une phrase",
    description: "Une phrase dans une seule langue suffit.",
    pageLanguageLabel: "Langue de la page",
    phraseLanguageLabel: "Langue de la phrase",
    phraseLabel: "Votre phrase",
    phrasePlaceholder: "Je n’ai jamais…",
    hint: "Pas besoin de traduction ni de niveau de piquant. La phrase restera en attente et n’apparaîtra pas encore dans le jeu.",
    submitButton: "Envoyer la phrase",
    saving: "Enregistrement…",
    saved: "Phrase enregistrée pour révision. Elle n’apparaîtra pas encore dans le jeu.",
    tooShort: "Saisissez une phrase d’au moins 5 caractères.",
    tooLong: "La phrase dépasse la limite de 500 caractères.",
    duplicate: "Cette phrase est déjà en attente dans cette langue.",
    failed: "Impossible d’enregistrer la phrase. Réessayez."
  }
};

const pageLanguage = document.querySelector("#page-language");
const phraseLanguage = document.querySelector("#submission-language");
const form = document.querySelector("#submission-form");
const phraseText = document.querySelector("#submission-text");
const submitButton = document.querySelector("#submission-button");
const feedback = document.querySelector("#submission-feedback");
let language = localStorage.getItem("yo-nunca-nunca-language") || "es";
let feedbackKey = "";

function applyLanguage() {
  const strings = copy[language] || copy.es;
  document.documentElement.lang = language;
  document.querySelectorAll("[data-i18n]").forEach((element) => {
    const key = element.dataset.i18n;
    if (strings[key]) element.textContent = strings[key];
  });
  document.querySelectorAll("[data-i18n-placeholder]").forEach((element) => {
    const key = element.dataset.i18nPlaceholder;
    if (strings[key]) element.placeholder = strings[key];
  });
  if (feedbackKey) feedback.textContent = strings[feedbackKey];
}

async function sendPhrase(event) {
  event.preventDefault();
  const strings = copy[language] || copy.es;
  submitButton.disabled = true;
  feedbackKey = "saving";
  applyLanguage();
  try {
    const response = await fetch("/api/v1/submissions", {
      method: "POST",
      cache: "no-store",
      headers: { "Accept": "application/json", "Content-Type": "application/json" },
      body: JSON.stringify({ text: phraseText.value, language: phraseLanguage.value })
    });
    const payload = await response.json();
    if (!response.ok) throw new Error(payload.error || "save-failed");
    phraseText.value = "";
    feedbackKey = "saved";
  } catch (error) {
    const errors = {
      "phrase-too-short": "tooShort",
      "phrase-too-long": "tooLong",
      "duplicate-phrase": "duplicate"
    };
    feedbackKey = errors[error.message] || "failed";
  } finally {
    submitButton.disabled = false;
    applyLanguage();
  }
}

pageLanguage.addEventListener("change", () => {
  const previousLanguage = language;
  language = pageLanguage.value;
  if (phraseLanguage.value === previousLanguage) phraseLanguage.value = language;
  localStorage.setItem("yo-nunca-nunca-language", language);
  applyLanguage();
});
form.addEventListener("submit", sendPhrase);

if (!["es", "en", "fr"].includes(language)) language = "es";
pageLanguage.value = language;
phraseLanguage.value = language;
applyLanguage();
