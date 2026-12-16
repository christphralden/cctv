import { Check, ChevronDown } from "lucide-react";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/ui/atoms/dropdown-menu";

export type CameraSelectItem = { id: string; label: string; active: boolean };

type Props = {
  items: CameraSelectItem[];
  onSelect: (id: string) => void;
};

export function CameraSelect({ items, onSelect }: Props) {
  const current = items.find((i) => i.active);
  return (
    <DropdownMenu>
      <DropdownMenuTrigger className="flex items-center gap-2 rounded-[4px] border border-white/5 bg-black/40 px-2 py-1 text-foreground outline-none backdrop-blur-md transition-colors hover:bg-white/[0.1] focus-visible:ring-1 focus-visible:ring-white/30 data-[state=open]:bg-white/[0.1]">
        {current?.label}
        <ChevronDown className="size-3" aria-hidden />
      </DropdownMenuTrigger>
      <DropdownMenuContent>
        {items.map((item) => (
          <DropdownMenuItem
            key={item.id}
            onSelect={() => onSelect(item.id)}
            aria-current={item.active ? "page" : undefined}
            className="text-sm"
          >
            {item.label}
            {item.active && <Check className="size-3" aria-hidden />}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
