import { Input, Label, Text, TextField } from "react-aria-components";
import { input } from "@/components/ui";

const zone = Intl.DateTimeFormat().resolvedOptions().timeZone.replaceAll("_", " ");

export function StartField({ value, onChange }: { value: string; onChange: (local: string) => void }) {
  return (
    <TextField value={value} onChange={onChange} type="datetime-local" className="flex flex-col gap-2">
      <Label className="font-bold">
        Starts <span className="font-normal text-ink-soft">(optional, {zone} time)</span>
      </Label>
      <Input className={`${input} max-w-72`} />
      <Text slot="description" className="text-sm text-ink-soft">
        People can write before then. Everyone sees the time in their own time zone.
      </Text>
    </TextField>
  );
}
