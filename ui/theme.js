// Colour theme: read the saved choice (light or dark; a first visit follows the computer's setting) before the page is painted
try { var th = localStorage.getItem("kslotfit.theme"); if (th !== "dark" && th !== "light") th = matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light"; document.documentElement.dataset.theme = th; } catch (e) { }
