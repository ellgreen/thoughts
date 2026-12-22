import { Button, Tooltip, TooltipTrigger, type ButtonProps } from "react-aria-components";
import { Kbd } from "@/keys/keys";
import { Icon, type IconName } from "./icons";

type Props = Omit<ButtonProps, "children" | "className" | "aria-label"> & { icon: IconName; label: string; keys?: string; className?: string };

export function IconButton({ icon, label, keys, className = "", ...button }: Props) {
  return (
    <TooltipTrigger delay={400}>
      <Button {...button} aria-label={label} className={`inline-flex size-11 shrink-0 items-center justify-center rounded-control text-ink transition-colors duration-150 hover:bg-blue-tint disabled:opacity-40 ${className}`}>
        <Icon name={icon} />
      </Button>
      <Tooltip offset={6} className="flex items-center gap-2 rounded-control border border-line bg-surface shadow-float px-2 py-1 text-sm font-semibold text-ink">
        {label}
        {keys && <Kbd keys={keys} />}
      </Tooltip>
    </TooltipTrigger>
  );
}
