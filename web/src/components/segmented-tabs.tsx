import type { ReactNode } from "react";
import { cn } from "@luixtech/ui";

export interface SegmentedTabItem<T extends string = string> {
  key: T;
  label: string;
  badge?: number;
  icon?: ReactNode;
}

interface SegmentedTabsProps<T extends string = string> {
  items: ReadonlyArray<SegmentedTabItem<T>>;
  value: T;
  onChange: (value: T) => void;
  className?: string;
  fullWidth?: boolean;
}

/**
 * Borderless segmented tab bar aligned with luix-video SettingsPage style.
 */
export function SegmentedTabs<T extends string = string>({
  items,
  value,
  onChange,
  className,
  fullWidth = false,
}: SegmentedTabsProps<T>) {
  return (
    <div
      className={cn(
        "inline-flex items-center gap-1 rounded-xl bg-muted/40 p-1 overflow-x-auto no-scrollbar max-w-full",
        fullWidth && "w-full",
        className,
      )}
    >
      {items.map((item) => {
        const active = item.key === value;
        return (
          <button
            key={item.key}
            type="button"
            onClick={() => onChange(item.key)}
            className={cn(
              "inline-flex items-center justify-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs whitespace-nowrap shrink-0 transition-all duration-150",
              fullWidth && "flex-1",
              active
                ? "bg-card text-foreground font-semibold shadow-xs"
                : "text-muted-foreground hover:text-foreground",
            )}
          >
            {item.icon}
            <span>{item.label}</span>
            {item.badge !== undefined && item.badge > 0 && (
              <span className="ml-0.5 rounded-full bg-muted px-1.5 py-0.5 text-[10px] font-bold tabular-nums leading-none text-muted-foreground">
                {item.badge}
              </span>
            )}
          </button>
        );
      })}
    </div>
  );
}
