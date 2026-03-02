document.body.addEventListener("oobSwap", (event) => {
  const { swapStyle, target, html } = event.detail;
  if (!swapStyle || !target) {
    console.warn(
      "ws.js: OOB Swap instruction missing swapStyle or target.",
      event.detail,
    );
    return;
  }
  console.log(
    `app.js: Processing OOB swap from WS payload: ${swapStyle} on ${target}`,
  );

  const targetElement = document.querySelector(target);
  if (!targetElement) {
    console.warn(
      `OOB Swap: target selector "${target}" not found in DOM.`,
    );
    return;
  }

  const parentElement = targetElement.parentElement;
  let newElement = null;

  switch (swapStyle.toLowerCase()) {
    case "outerhtml":
      const tempWrapper = document.createElement("div");
      tempWrapper.innerHTML = html;
      newElement = tempWrapper.firstElementChild;
      if (newElement) {
        targetElement.replaceWith(newElement);
      } else {
        targetElement.remove();
      }
      break;
    case "innerhtml":
      targetElement.innerHTML = html;
      newElement = targetElement;
      break;
    case "beforeend":
      targetElement.insertAdjacentHTML("beforeend", html);
      newElement = targetElement.lastElementChild;
      break;
    case "afterbegin":
      targetElement.insertAdjacentHTML("afterbegin", html);
      newElement = targetElement.firstElementChild;
      break;
    case "beforebegin":
      targetElement.insertAdjacentHTML("beforebegin", html);
      newElement = targetElement.previousElementSibling;
      break;
    case "afterend":
      targetElement.insertAdjacentHTML("afterend", html);
      newElement = targetElement.nextElementSibling;
      break;
    case "delete":
      targetElement.remove();
      newElement = parentElement;
      break;
    default:
      console.warn(`Unsupported OOB swap style from WS: ${swapStyle}`);
      return;
  }

  let elementToProcess = newElement || parentElement;
  if (!elementToProcess) {
    elementToProcess = document.body;
  }

  console.log(
    "app.js: Post-swap processing on element:",
    elementToProcess,
  );

  htmx.process(elementToProcess);
  document.body.dispatchEvent(
    new CustomEvent("contentSwapped", {
      detail: {
        target:
          swapStyle.toLowerCase() === "outerhtml" ||
          swapStyle.toLowerCase() === "delete"
            ? parentElement
            : targetElement,
        elt: newElement || parentElement,
      },
    }),
  );
});
