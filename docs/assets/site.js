// Estilo de las capturas (Material 3 Expressive, Pixel Art, Bento o
// Neobrutalismo) y el visor.
(() => {
  const styles = { m3: "m3-expressive", pixel: "pixel-art", bento: "bento", brutal: "neo-brutalism" };

  // Una captura con data-shot="nombre" es capturas/nombre-<estilo>.png; con
  // data-m3 y data-pixel, cada estilo tiene su archivo.
  function srcFor(img, style) {
    if (img.dataset.shot) return `capturas/${img.dataset.shot}-${styles[style]}.png`;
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

  // Copiar el comando de instalación.
  for (const btn of document.querySelectorAll(".copy")) {
    btn.addEventListener("click", async () => {
      const text = document.getElementById(btn.dataset.target).textContent;
      try {
        await navigator.clipboard.writeText(text);
        btn.textContent = "¡Copiado!";
      } catch (e) {
        btn.textContent = "Seleccionalo y copialo";
      }
      setTimeout(() => (btn.textContent = "Copiar"), 1800);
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
