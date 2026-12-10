// The app's own Alpine stores, directives and components, beside the
// template's in alpine.js, so that file stays the template's and an update to
// it merges cleanly. Register them here, e.g.
//
//   document.addEventListener('alpine:init', () => {
//       Alpine.data('ordersLineEdit', () => ({ ... }));
//   });
//
// Name them as pkg/ui/CLAUDE.md says, then rebuild the bundle
// (task gen:esbuild).
