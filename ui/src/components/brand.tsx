const sizes = {
  sm: "text-[28px]",
  lg: "text-[clamp(64px,14vw,128px)]",
};

export function Wordmark({ size = "sm" }: { size?: keyof typeof sizes }) {
  return (
    <span className={`relative inline-block font-display leading-none ${sizes[size]}`}>
      <span aria-hidden="true" className="absolute top-[0.035em] left-[0.045em] text-pink">
        thoughts
      </span>
      <span className="relative text-blue">thoughts</span>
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
