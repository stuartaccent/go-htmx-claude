import htmx from 'htmx.org'

window.htmx = htmx
htmx.config.includeIndicatorCSS = false
// No settle delay: htmx's settle step copies each old element's attributes onto
// its same-id replacement for CSS transitions (unused here), which sets a
// focused input's value property to the stale value and never restores it --
// e.g. pressing Enter in a dialog that re-renders with errors blanks the field.
htmx.config.defaultSettleDelay = 0

document.body.addEventListener('htmx:before:swap', function (evt) {
  const status = evt.detail.ctx?.response?.status;
  
  // Restore HTMX 1 default behavior: only swap 2xx and 422
  if (status >= 400 && status !== 422) {
    evt.preventDefault();
    
    if (status === 404) {
      alert("Error: Not Found (404)");
    } else if (status === 413) {
      alert("Error: Too large to upload (413)");
    }
  } else if (status === 422) {
    // htmx v4: errors can swap if we don't preventDefault or if we configure noSwap
    if (evt.detail.ctx) {
      evt.detail.ctx.swap = evt.detail.ctx.swap === "none" ? "innerHTML" : evt.detail.ctx.swap;
    }
  }
});

// htmx 4.0.1+ drops a response whose target has gone, so a save refused after
// its dialog was closed would say nothing. Aim it at #dialog, which stays: its
// partial reopens the dialog and its toast shows. No main swap, so an empty
// success can't clear a dialog opened since. On document, not body: that's
// where htmx fires events for a removed element.
document.addEventListener('htmx:before:response', (evt) => {
  const { ctx } = evt.detail;
  if (ctx.target?.isConnected === false && ctx.sourceElement.closest('#form-dialog')) {
    ctx.target = document.getElementById('dialog');
    ctx.swap = 'none';
  }
});

// hx-confirm asks in #confirm-dialog (components.DialogConfirm) instead of
// window.confirm; htmx holds the request until issueRequest/dropRequest.
// Esc or a backdrop click closes with no "ok", so drops it.
document.body.addEventListener('htmx:confirm', (evt) => {
  const dialog = document.getElementById('confirm-dialog');
  if (!dialog) return;
  evt.preventDefault();
  const { ctx, issueRequest, dropRequest } = evt.detail;
  dialog.querySelector('[data-message]').textContent = ctx.confirm;
  dialog.returnValue = '';
  dialog.addEventListener('close', () => {
    dialog.returnValue === 'ok' ? issueRequest() : dropRequest();
  }, { once: true });
  dialog.showModal();
});

document.body.addEventListener('htmx:after:swap', (e) => {
  if (window.Alpine) Alpine.initTree(e.target);
});
