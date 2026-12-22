const mouths = ["M6.6 14c1-2 2-2.8 3.4-2.8s2.4.8 3.4 2.8", "M7 13.4c1-1 1.9-1.3 3-1.3s2 .3 3 1.3", "M7 12.8h6", "M7 12.2c1 1 1.9 1.3 3 1.3s2-.3 3-1.3", "M6.4 11.4h7.2c-.3 2.2-1.7 3.4-3.6 3.4s-3.3-1.2-3.6-3.4z"];

export function MoodFace({ mood, className = "size-7" }: { mood: number; className?: string }) {
  return (
    <svg viewBox="0 0 20 20" className={`shrink-0 fill-none stroke-current stroke-[1.4] [stroke-linecap:round] [stroke-linejoin:round] ${className}`} aria-hidden="true">
      <circle cx="10" cy="10" r="7.8" />
      <path d="M7.4 8h.01M12.6 8h.01" className="stroke-[2]" />
      <path d={mouths[mood - 1]} />
    </svg>
  );
}
