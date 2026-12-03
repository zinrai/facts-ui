// Copying the host names of a page. Nothing is sorted or filtered here:
// the inventory answers in the order a page shows, and the browser does
// not hold thousands of rows to rearrange.
(function () {
  // execCommand, not only navigator.clipboard: the clipboard API exists
  // only over HTTPS, and the inventory may be served over plain HTTP.
  document.querySelectorAll("button[data-copy]").forEach(function (button) {
    const source = document.getElementById(button.dataset.copy);
    const label = button.textContent;
    button.addEventListener("click", function () {
      source.select();
      const done = function () {
        button.textContent = "Copied";
        setTimeout(function () { button.textContent = label; }, 1500);
      };
      if (navigator.clipboard && window.isSecureContext) {
        navigator.clipboard.writeText(source.value).then(done);
        return;
      }
      if (document.execCommand("copy")) done();
    });
  });
})();
