import { cn } from "@/lib/cn";
import { MonoLabel } from "@/ui/atoms/mono-label";
import { SoftLink } from "@/ui/atoms/soft-link";

export type SwitcherItem = {
  id: string;
  label: string;
  href: string;
  active: boolean;
};

type Props = { items: SwitcherItem[]; onSelect: (id: string) => void };

export function CameraSwitcherPanel({ items, onSelect }: Props) {
  return (
    <aside className="absolute left-4 top-1/2 w-40 -translate-y-1/2 rounded border border-white/10 bg-black/40 p-3 backdrop-blur-md shadow-glass-inset md:w-52">
      <nav className="space-y-1">
        {items.map((item) => (
          <SoftLink
            key={item.id}
            href={item.href}
            onNavigate={() => onSelect(item.id)}
            aria-current={item.active ? "page" : undefined}
            className={cn(
              "flex items-center rounded px-3 py-3 transition-colors",
              item.active
                ? "bg-white/[0.1] text-foreground"
                : "text-muted-foreground hover:bg-white/[0.06] hover:text-foreground",
            )}
          >
            <MonoLabel className="tracking-[0.06em]">{item.label}</MonoLabel>
          </SoftLink>
        ))}
      </nav>
    </aside>
  );
}
