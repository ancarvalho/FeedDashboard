document.body.addEventListener("loadAssets", function (event) {
  console.log("HITTING loadWidgetAssets");
  if (event.detail) {
    const { scriptPath, stylesheetPath } = event.detail;

    if (stylesheetPath) {
      const fullStylesheetUrl = `/static/${stylesheetPath}`;
      if (
        !document.head.querySelector(
          `link[href="${fullStylesheetUrl}"]`,
        )
      ) {
        console.log(
          "AssetLoader: Injecting new stylesheet:",
          fullStylesheetUrl,
        );
        const link = document.createElement("link");
        link.rel = "stylesheet";
        link.href = fullStylesheetUrl;
        document.head.appendChild(link);
      } else {
        console.log(
          "AssetLoader: Stylesheet already exists:",
          fullStylesheetUrl,
        );
      }
    }

    if (scriptPath) {
      const fullScriptUrl = `/static/${scriptPath}`;
      if (
        !document.body.querySelector(`script[src="${fullScriptUrl}"]`)
      ) {
        console.log(
          "AssetLoader: Injecting new script:",
          fullScriptUrl,
        );
        const script = document.createElement("script");
        script.src = fullScriptUrl;
        script.async = false;
        document.body.appendChild(script);
      } else {
        console.log(
          "AssetLoader: Script already exists:",
          fullScriptUrl,
        );
      }
    }
  }
});
