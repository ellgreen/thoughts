const sizes = {
  sm: "h-[34px] bg-(image:--wordmark)",
  lg: "h-[clamp(76px,17vw,150px)] bg-(image:--wordmark-lg)",
};

export function Wordmark({ size = "sm" }: { size?: keyof typeof sizes }) {
  return <span role="img" aria-label="thoughts" className={`inline-block aspect-[320/85] bg-contain bg-left bg-no-repeat align-middle ${sizes[size]}`} />;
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
