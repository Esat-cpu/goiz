(() => {
  const key = "ready-go-theme";
  const root = document.documentElement;
  try {
    if (localStorage.getItem(key) === "dark") root.dataset.theme = "dark";
  } catch {
    // Theme selection works when browser storage is unavailable.
  }

  document.addEventListener("DOMContentLoaded", () => {
    const control = document.querySelector(".theme-button");
    control.setAttribute("aria-pressed", String(root.dataset.theme === "dark"));
    control.addEventListener("click", () => {
      const theme = root.dataset.theme === "dark" ? "light" : "dark";
      root.dataset.theme = theme;
      control.setAttribute("aria-pressed", String(theme === "dark"));
      try {
        localStorage.setItem(key, theme);
      } catch {
        // Keep the current page's selection.
      }
    });
  });
})();
