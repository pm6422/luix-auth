import { useState, type ReactNode } from "react";
import {
  Button,
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuTrigger,
} from "@luixtech/ui";
import { DotsThreeIcon } from "@phosphor-icons/react";

interface RowActionsMenuProps {
  /** The name of the entry, for screen readers. */
  name: string;
  /** The menu stays open behind the dialogs of its items, so they close it when they are done. */
  children: (close: () => void) => ReactNode;
}

export function RowActionsMenu({ name, children }: RowActionsMenuProps) {
  const [open, setOpen] = useState(false);

  return (
    <div className="flex justify-end pr-2">
      <DropdownMenu open={open} onOpenChange={setOpen}>
        <DropdownMenuTrigger asChild>
          <Button
            variant="ghost"
            className="h-8 w-8 p-0"
            aria-label={`Actions for ${name}`}
          >
            <DotsThreeIcon weight="bold" size={16} />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          {children(() => setOpen(false))}
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  );
}
