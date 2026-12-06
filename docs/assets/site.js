// Estilo de las capturas (Material 3 Expressive, Pixel Art, Bento o
// Neobrutalismo) y el visor.
(() => {
  const styles = { m3: "m3-expressive", pixel: "pixel-art", bento: "bento", brutal: "neo-brutalism" };
  // Las capturas están al lado de assets/: sirve igual para / y para /en/.
  const shots = new URL("../capturas/", document.currentScript.src).href;

  // Una captura con data-shot="nombre" es capturas/nombre-<estilo>.png; con
  // data-m3 y data-pixel, cada estilo tiene su archivo.
  function srcFor(img, style) {
    if (img.dataset.shot) return `${shots}${img.dataset.shot}-${styles[style]}.png`;
    return img.dataset[style] || img.dataset.m3 || img.getAttribute("src");
  }

  function apply(style) {
    for (const k of Object.keys(styles)) document.body.classList.toggle(k, k === style && k !== "m3");
    for (const img of document.querySelectorAll("img[data-shot], img[data-m3]")) img.src = srcFor(img, style);
    for (const b of document.querySelectorAll(".toggle button")) b.setAttribute("aria-pressed", String(b.dataset.style === style));
    try { localStorage.setItem("cactus-style", style); } catch (e) {}
  }

  for (const b of document.querySelectorAll(".toggle button")) b.addEventListener("click", () => apply(b.dataset.style));
  let saved = "m3";
  try { saved = localStorage.getItem("cactus-style") || "m3"; } catch (e) {}
  apply(saved);

  // Idioma: cada uno tiene su página (/, /en/, /pt/, /ja/). Elegir uno lo
  // recuerda; la primera vez, la página en español lleva al idioma del
  // navegador si es otro de los que hay.
  const lang = document.documentElement.lang;
  const langs = ["es", "en", "pt", "ja"];
  for (const a of document.querySelectorAll(".lang a")) {
    a.addEventListener("click", () => {
      try { localStorage.setItem("cactus-lang", a.hreflang); } catch (e) {}
    });
  }
  if (lang === "es") {
    let saved = null;
    try { saved = localStorage.getItem("cactus-lang"); } catch (e) {}
    const browser = (navigator.language || "").slice(0, 2).toLowerCase();
    const want = saved || browser;
    if (want !== "es" && langs.includes(want)) location.replace(want + "/" + location.hash);
  }

  const texts = {
    es: { copy: "Copiar", copied: "¡Copiado!", manual: "Seleccionalo y copialo" },
    en: { copy: "Copy", copied: "Copied!", manual: "Select it and copy it" },
    pt: { copy: "Copiar", copied: "Copiado!", manual: "Selecione e copie" },
    ja: { copy: "コピー", copied: "コピーしました", manual: "選択してコピーしてください" },
  };
  const t = texts[lang] || texts.es;

  // Copiar el comando de instalación.
  for (const btn of document.querySelectorAll(".copy")) {
    btn.addEventListener("click", async () => {
      const text = document.getElementById(btn.dataset.target).textContent;
      try {
        await navigator.clipboard.writeText(text);
        btn.textContent = t.copied;
      } catch (e) {
        btn.textContent = t.manual;
      }
      setTimeout(() => (btn.textContent = t.copy), 1800);
    });
  }

  // Visor: clic en una captura la agranda; clic o Esc la cierra.
  const viewer = document.querySelector(".viewer");
  const big = viewer.querySelector("img");
  const caption = viewer.querySelector("p");
  document.addEventListener("click", (e) => {
    const img = e.target.closest("figure img");
    if (!img) return;
    big.src = img.src;
    big.alt = img.alt;
    caption.textContent = img.closest("figure").querySelector("figcaption")?.textContent || img.alt;
    viewer.classList.add("open");
  });
  viewer.addEventListener("click", () => viewer.classList.remove("open"));
  document.addEventListener("keydown", (e) => { if (e.key === "Escape") viewer.classList.remove("open"); });
})();
