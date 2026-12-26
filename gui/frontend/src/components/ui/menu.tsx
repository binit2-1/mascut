import { Menu as MenuPrimitive } from "@base-ui/react/menu";
import type * as React from "react";
import { itemClass, popupClass, useHost } from "./popup";

/** A button that opens a list of things to do. */
function Menu({
  trigger,
  side = "bottom",
  align = "start",
  children,
}: {
  trigger: React.ReactElement<Record<string, unknown>>;
  side?: "top" | "bottom";
  align?: "start" | "end";
  children: React.ReactNode;
}) {
  const { host, find } = useHost();
  return (
    <MenuPrimitive.Root>
      <MenuPrimitive.Trigger ref={find} render={trigger} />
      <MenuPrimitive.Portal container={host}>
        <MenuPrimitive.Positioner
          className="isolate z-50 outline-none"
          side={side}
          align={align}
          sideOffset={6}
        >
          <MenuPrimitive.Popup data-slot="menu-content" className={popupClass}>
            {children}
          </MenuPrimitive.Popup>
        </MenuPrimitive.Positioner>
      </MenuPrimitive.Portal>
    </MenuPrimitive.Root>
  );
}

function MenuItem({
  icon,
  note,
  onClick,
  children,
}: {
  icon?: React.ReactNode;
  note?: string;
  onClick: () => void;
  children: React.ReactNode;
}) {
  return (
    <MenuPrimitive.Item data-slot="menu-item" className={itemClass} onClick={onClick}>
      {icon}
      <span className="whitespace-nowrap">{children}</span>
      {note && <small className="ml-auto pl-4 text-muted-foreground">{note}</small>}
    </MenuPrimitive.Item>
  );
}

export { Menu, MenuItem };
