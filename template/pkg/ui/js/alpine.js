import Alpine from '@alpinejs/csp'
import persist from '@alpinejs/persist'
// The app's own components (app.js) register on alpine:init too, before
// Alpine.start() below.
import './app.js'

Alpine.plugin(persist)

window.Alpine = Alpine

document.addEventListener('alpine:init', () => {
    Alpine.store('darkMode', {
        on: Alpine.$persist(document.documentElement.getAttribute('data-theme') === "dark").as('darkMode_on'),
        toggle() {
            this.on = !this.on
            document.documentElement.setAttribute('data-theme', this.theme())
        },
        theme() {
            return this.on ? 'dark' : 'light'
        },
        init() {
            document.documentElement.setAttribute('data-theme', this.theme())
        },
        print() {
            document.documentElement.setAttribute('data-theme', 'light')
            window.addEventListener('afterprint', () => {
                document.documentElement.setAttribute('data-theme', this.theme())
            }, { once: true })
            window.print()
        }
    });

    Alpine.data('autoDismiss', (delay = 5000) => ({
        init() {
            setTimeout(() => {
                this.$el.remove();
            }, delay);
        }
    }));

    Alpine.data('navPrefApp', () => ({
        mode: 'pinned',
        collapsed: false,
        clickOpen: false,
        ready: false,
        isMobile: window.innerWidth < 1024,
        sidebarHeight: '',
        init() {
            const stored = localStorage.getItem('sidebarMode');
            if (stored) this.mode = stored;
            window.addEventListener('resize', () => {
                this.isMobile = window.innerWidth < 1024;
            });
            this.fitSidebar();
            setTimeout(() => { this.ready = true; }, 50);
        },
        // The window scrolls, so the sidebar's panel sticks to its top and is
        // as tall as the part of the content area on screen, less the gap the
        // nav keeps round it: the links stay in view, and the footer sits at
        // the bottom of the window or of the content, whichever is higher.
        // Once per frame.
        fitSidebar() {
            const row = this.$refs.sidebarRow;
            if (!row) return;
            const nav = row.querySelector(':scope > nav');
            let queued = false;
            const fit = () => {
                queued = false;
                const r = row.getBoundingClientRect();
                const cs = getComputedStyle(nav);
                const gap = parseFloat(cs.paddingTop) + parseFloat(cs.paddingBottom);
                const visible = Math.min(window.innerHeight, r.bottom) - Math.max(0, r.top);
                this.sidebarHeight = `height: ${Math.max(visible - gap, 0)}px`;
            };
            const queue = () => {
                if (!queued) {
                    queued = true;
                    requestAnimationFrame(fit);
                }
            };
            fit();
            window.addEventListener('scroll', queue, { passive: true });
            window.addEventListener('resize', queue);
            new ResizeObserver(queue).observe(row);
        },
        save() {
            localStorage.setItem('sidebarMode', this.mode);
        },
        setMode(newMode) {
            this.mode = newMode;
            this.save();
        },
        toggleCollapsed() {
            this.collapsed = !this.collapsed;
        },
        openClick() {
            this.clickOpen = true;
        },
        closeClick() {
            this.clickOpen = false;
        },
    }));
});

Alpine.start();
