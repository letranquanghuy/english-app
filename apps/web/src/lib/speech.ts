// Speech with the browser's built-in Web Speech API (free, offline on most
// devices). Natural-sounding TTS is a later feature (AGENTS.md §2).

export function canSpeak(): boolean {
  return "speechSynthesis" in window;
}

/** Reads text aloud in US English; rate 1 is normal speed, 0.75 slower. */
export function speak(text: string, rate = 1): void {
  // Stop anything still playing so repeated taps don't queue up.
  window.speechSynthesis.cancel();
  const utterance = new SpeechSynthesisUtterance(text);
  utterance.lang = "en-US";
  utterance.rate = rate;
  window.speechSynthesis.speak(utterance);
}
