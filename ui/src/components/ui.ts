export const button = {
  solid:
    "inline-flex min-h-12 items-center justify-center gap-2 rounded-control bg-ink px-5 font-semibold text-paper outline-offset-2 transition-colors duration-150 hover:bg-ink/88 data-pressed:bg-ink/80 disabled:opacity-60",
  line: "inline-flex min-h-11 items-center justify-center gap-2 rounded-control border border-edge bg-surface px-4 font-semibold text-ink outline-offset-2 transition-colors duration-150 hover:bg-blue-tint disabled:opacity-60",
  quiet:
    "inline-flex min-h-11 items-center justify-center gap-2 px-3 font-semibold text-ink underline-offset-4 hover:underline data-pressed:translate-y-px",
};

export const input =
  "block min-h-12 w-full rounded-control border border-edge bg-surface px-3 text-base text-ink placeholder:text-ink-soft focus:border-ink data-invalid:border-pink";

export function initials(name: string) {
  const parts = name.trim().split(/\s+/);
  return ((parts[0]?.[0] ?? "") + (parts.length > 1 ? parts[parts.length - 1][0] : "")).toUpperCase();
}
