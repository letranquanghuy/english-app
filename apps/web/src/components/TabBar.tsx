import { Link } from "@tanstack/react-router";
import { BookOpenText, CircleUser, Headphones, Layers } from "lucide-react";

// Links get data-status="active" on their own page (and the pages below it).
const item =
  "flex flex-col items-center justify-center gap-1 rounded-xl py-2 text-xs font-medium text-muted-foreground transition-colors duration-150 outline-none hover:text-foreground data-[status=active]:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50";

/** Bottom navigation for signed-in pages: the modules, then the account page. */
export function TabBar() {
  return (
    <nav
      aria-label="Main"
      className="fixed inset-x-0 bottom-0 border-t bg-background pb-[env(safe-area-inset-bottom)]"
    >
      <div className="mx-auto grid max-w-md grid-cols-4 gap-1 px-2 py-1">
        <Link to="/vocab" className={item}>
          <Layers className="size-5" aria-hidden />
          Vocabulary
        </Link>
        <Link to="/grammar" className={item}>
          <BookOpenText className="size-5" aria-hidden />
          Grammar
        </Link>
        <Link to="/dictation" className={item}>
          <Headphones className="size-5" aria-hidden />
          Dictation
        </Link>
        <Link to="/account" className={item}>
          <CircleUser className="size-5" aria-hidden />
          Account
        </Link>
      </div>
    </nav>
  );
}
