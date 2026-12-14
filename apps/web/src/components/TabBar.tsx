import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { BookOpenText, Layers, LogOut } from "lucide-react";

import { signOut } from "@/features/auth/queries";

// Links get data-status="active" on their own page (and the pages below it).
const item =
  "flex flex-col items-center justify-center gap-1 rounded-xl py-2 text-xs font-medium text-muted-foreground transition-colors duration-150 outline-none hover:text-foreground data-[status=active]:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:opacity-50";

/** Bottom navigation for signed-in pages: the modules, then sign out. */
export function TabBar() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const logout = useMutation({
    mutationFn: signOut,
    onSuccess: async () => {
      queryClient.clear();
      await navigate({ to: "/sign-in" });
    },
  });

  return (
    <nav
      aria-label="Main"
      className="fixed inset-x-0 bottom-0 border-t bg-background pb-[env(safe-area-inset-bottom)]"
    >
      <div className="mx-auto grid max-w-md grid-cols-3 gap-2 px-4 py-1">
        <Link to="/vocab" className={item}>
          <Layers className="size-5" aria-hidden />
          Vocabulary
        </Link>
        <Link to="/grammar" className={item}>
          <BookOpenText className="size-5" aria-hidden />
          Grammar
        </Link>
        <button
          type="button"
          className={item}
          disabled={logout.isPending}
          onClick={() => logout.mutate()}
        >
          <LogOut className="size-5" aria-hidden />
          Sign out
        </button>
      </div>
    </nav>
  );
}
