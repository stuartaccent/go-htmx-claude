// The icons the template's own pages and components use, and the common
// actions (edit, add, remove, copy, print …). The app's own go in icons.js,
// so this file stays the template's: an update to it merges cleanly.
import {
    createIcons,
    ArrowUpDown,
    BookOpen,
    ChevronDown,
    CircleX,
    Dot,
    Ellipsis,
    FileText,
    House,
    Info,
    KeyRound,
    List,
    LogOut,
    Menu,
    Moon,
    MousePointer2,
    PanelLeft,
    PanelLeftOpen,
    Pin,
    Plus,
    Printer,
    Search,
    Settings,
    SquarePen,
    Sun,
    Users,
    X
} from 'lucide';
import { icons } from './icons.js';

const appIcons = {
    ArrowUpDown,
    BookOpen,
    ChevronDown,
    CircleX,
    Dot,
    Ellipsis,
    FileText,
    House,
    Info,
    KeyRound,
    List,
    LogOut,
    Menu,
    Moon,
    MousePointer2,
    PanelLeft,
    PanelLeftOpen,
    Pin,
    Plus,
    Printer,
    Search,
    Settings,
    SquarePen,
    Sun,
    Users,
    X,
    ...icons,
};

const initIcons = () => createIcons({ icons: appIcons, inTemplates: true });

initIcons();

// Use a MutationObserver to catch ALL DOM changes (HTMX swaps, OOB swaps, and Alpine.js x-if/x-for insertions)
const observer = new MutationObserver((mutations) => {
    let hasNewNodes = false;
    for (const m of mutations) {
        if (m.addedNodes.length > 0) {
            hasNewNodes = true;
            break;
        }
    }
    if (hasNewNodes) {
        // Disconnect while we update to avoid infinite loops from our own DOM changes
        observer.disconnect();
        initIcons();
        observer.observe(document.body, { childList: true, subtree: true });
    }
});

observer.observe(document.body, { childList: true, subtree: true });