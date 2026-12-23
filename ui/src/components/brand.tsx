const sizes = { sm: "h-[31px]", lg: "h-[clamp(52px,11vw,104px)]" };

// The bubbles' place is repeated in docs/brand/wordmark.css.
export function Wordmark({ size = "sm" }: { size?: keyof typeof sizes }) {
  return (
    <span role="img" aria-label="thoughts" className={`relative inline-block aspect-[454.4/97.7] align-middle ${sizes[size]}`}>
      <span className="absolute inset-0 bg-ink mask-(--letters) mask-contain mask-no-repeat" />
      <span className="absolute top-[17.81%] left-[22.62%] h-[72.55%] w-[18.79%] bg-(image:--bubbles) bg-contain bg-no-repeat" />
    </span>
  );
}

export function Mark({ size = 32 }: { size?: number }) {
  return (
    <span
      aria-hidden="true"
      className="inline-block bg-(image:--mark) bg-contain bg-center bg-no-repeat"
      style={{ width: size, height: size }}
    />
  );
}
