import darkLogo from "@/assets/dark.svg";
import iconLogo from "@/assets/icon.svg";
import lightLogo from "@/assets/light.svg";

export default function Logo({ collapsed = false }: { collapsed?: boolean }) {
  if (collapsed) {
    return <img src={iconLogo} alt="Nagare" className="size-4 shrink-0" />;
  }

  return (
    <>
      <img src={lightLogo} alt="Nagare" className="h-7 w-auto dark:hidden" />
      <img
        src={darkLogo}
        alt="Nagare"
        className="hidden h-7 w-auto dark:block"
      />
    </>
  );
}
