// Mascut's logo. The word is a shape filled with the text colour, so it fits
// the dark and the light look. The mark alone is only a decoration.
import mark from "../brand/mark.webp";

export function Mark({ size }: { size: number }) {
  return <img className="logo-mark" src={mark} alt="" height={size} draggable={false} />;
}

export default function Logo({ size }: { size: number }) {
  return (
    <span className="logo" role="img" aria-label="Mascut" style={{ height: size, gap: size * 0.36 }}>
      <Mark size={size} />
      <span className="logo-word" />
    </span>
  );
}
