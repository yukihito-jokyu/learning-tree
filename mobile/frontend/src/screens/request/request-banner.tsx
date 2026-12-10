import { Link } from "@tanstack/react-router";
import { Banner } from "@learning-tree/ui/components/banner";
import { buttonVariants } from "@learning-tree/ui/components/button";
import type { RequestBanner as RequestBannerText } from "./request-errors";

type RequestBannerProps = {
  banner: RequestBannerText | undefined;
  // PC が断ったときに移る先に付ける ref
  focusRef: (element: HTMLElement | null) => void;
};

// フォームの上の帯。PC の断りや送れなかったことを示し、設定からつなぐと直るときは「設定を開く」を添える
// （ui.md の「PC_OFFLINEは送れないことと設定からつなぐ方法を示す」、デザインの帯）
export function RequestBanner({ banner, focusRef }: RequestBannerProps) {
  return (
    <div ref={focusRef} tabIndex={-1} className="flex flex-col gap-2 outline-none empty:hidden">
      {banner === undefined ? null : (
        <>
          <Banner kind="destructive" title={banner.title} description={banner.description} />
          {banner.settings ? (
            <Link to="/settings" className={buttonVariants({ variant: "outline" })}>
              設定を開く
            </Link>
          ) : null}
        </>
      )}
    </div>
  );
}
