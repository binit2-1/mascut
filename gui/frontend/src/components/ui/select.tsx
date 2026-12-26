import { Select as SelectPrimitive } from "@base-ui/react/select";
import { CaretDownIcon, CheckIcon } from "@phosphor-icons/react";
import type * as React from "react";
import { cn } from "@/lib/utils";
import { itemClass, popupClass, useHost } from "./popup";

/** A list to choose from whose entries can have an icon. */
function Select({
  value,
  onValue,
  onOpen,
  disabled,
  label,
  title,
  shown,
  className,
  children,
}: {
  value: string;
  onValue: (value: string) => void;
  onOpen?: () => void;
  disabled?: boolean;
  label: string;
  title?: string;
  shown: React.ReactNode;
  className?: string;
  children: React.ReactNode;
}) {
  const { host, find } = useHost();
  return (
    <SelectPrimitive.Root
      value={value}
      disabled={disabled}
      onValueChange={(v) => v !== null && onValue(v)}
      onOpenChange={(open) => open && onOpen?.()}
    >
      <SelectPrimitive.Trigger
        ref={find}
        data-slot="select"
        aria-label={label}
        title={title}
        className={cn(
          "inline-flex h-7 w-fit max-w-full min-w-0 items-center gap-1.5 rounded-lg border border-input bg-transparent px-2.5 text-[13px] outline-none select-none hover:bg-muted/50 focus-visible:border-ring disabled:opacity-50 [&_svg]:shrink-0",
          className,
        )}
      >
        {shown}
        <CaretDownIcon size={13} className="ml-auto text-muted-foreground" aria-hidden="true" />
      </SelectPrimitive.Trigger>
      <SelectPrimitive.Portal container={host}>
        <SelectPrimitive.Positioner
          className="isolate z-50 outline-none"
          align="start"
          sideOffset={4}
          alignItemWithTrigger={false}
        >
          <SelectPrimitive.Popup data-slot="select-content" className={popupClass}>
            {children}
          </SelectPrimitive.Popup>
        </SelectPrimitive.Positioner>
      </SelectPrimitive.Portal>
    </SelectPrimitive.Root>
  );
}

function SelectGroup({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <SelectPrimitive.Group className="not-first:mt-1 not-first:border-t not-first:border-border not-first:pt-1">
      <SelectPrimitive.GroupLabel className="px-2 py-1 text-xs text-muted-foreground">
        {label}
      </SelectPrimitive.GroupLabel>
      {children}
    </SelectPrimitive.Group>
  );
}

function SelectItem({ value, note, children }: { value: string; note?: string; children: React.ReactNode }) {
  return (
    <SelectPrimitive.Item data-slot="select-item" data-value={value} value={value} className={itemClass}>
      <SelectPrimitive.ItemText className="flex items-center gap-2 whitespace-nowrap">
        {children}
      </SelectPrimitive.ItemText>
      {note && <small className="text-muted-foreground">{note}</small>}
      <span className="ml-auto grid size-4 place-items-center">
        <SelectPrimitive.ItemIndicator>
          <CheckIcon size={13} weight="bold" />
        </SelectPrimitive.ItemIndicator>
      </span>
    </SelectPrimitive.Item>
  );
}

export { Select, SelectGroup, SelectItem };
