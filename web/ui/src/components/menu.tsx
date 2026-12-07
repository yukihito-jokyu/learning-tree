import type * as React from "react";
import { createContext, use, useCallback, useId, useImperativeHandle, useRef, useState } from "react";
import { cn } from "@learning-tree/ui/lib/utils";

type MenuProps = {
  // 開くボタンと一覧の名前（「<名前>のメニュー」）。ボタンはアイコンだけなので、読み上げの名前はこれだけになる
  label: string;
  // 開くボタンのアイコン
  icon: React.ReactNode;
  // MenuItem・MenuLink・MenuSeparator。7個まで
  children: React.ReactNode;
  // 置き場所（absolute など）を使う側が決める
  className?: string;
  // 一覧をそろえる側。end（既定）は一覧の右端を開くボタンの右端にそろえて左へ開き、start は左端をそろえて右へ開く
  align?: "start" | "end";
};

// 開くボタンの外から Menu を開く手立て。returnTo は、閉じたときにフォーカスを戻す所（開いた所）
export type MenuHandle = { open: (returnTo: HTMLElement) => void };

// 中の Menu から MenuHandle を受け取る ref を配る所。帯のマップが段ごとに置き、帯の Shift+F10 でその段の Menu を開く
export const MenuHandleContext = createContext<React.Ref<MenuHandle>>(null);

// 開いたときにフォーカスを移す先
type FocusTarget = "first" | "last";

const itemSelector = '[role="menuitem"]';

// 項目の見た目。ボタンとリンクで同じにする
const itemClass =
  "flex min-h-11 w-full items-center gap-3 rounded-sm px-3 text-left text-body text-foreground no-underline outline-none transition-colors duration-120 ease-standard hover:bg-accent focus-visible:bg-accent [&_svg]:size-5 [&_svg]:shrink-0";

// 一覧の見た目。左右のそろえ方は align で足す
const listClass =
  "absolute top-full z-20 mt-1 flex min-w-55 flex-col rounded-lg border border-border bg-popover p-1 text-foreground shadow-card dark:shadow-none";

function isItem(target: EventTarget): boolean {
  return target instanceof Element && target.closest(itemSelector) !== null;
}

function menuItems(menu: HTMLElement | null): HTMLElement[] {
  return menu === null ? [] : [...menu.querySelectorAll<HTMLElement>(itemSelector)];
}

// 晴天の Menu（rules 3.1）。アイコンだけのボタンで、操作の一覧を開く。PC だけで使う。
// shadcn の dropdown-menu は radix-ui などの外の部品が増えるので使わず、WAI-ARIA のメニューボタンの形を HTML で作る。
// 開くと最初の項目へフォーカスが移り、上下の矢印・Home・End で項目を移る。Esc で閉じて開くボタンへ戻り、
// Tab・Shift+Tab を押すか、ほかの場所を押してフォーカスが外へ出ると閉じる。項目を選ぶと閉じて開くボタンへ戻ってから項目の操作が続く
// （項目が開いた Dialog が、閉じたときにフォーカスを開くボタンへ戻せるようにするため）
// MenuHandleContext の open で開くボタンの外から開いたときは、閉じると開いた所へフォーカスを戻す（項目の操作の後で戻す）
export function Menu({ label, icon, children, className, align = "end" }: MenuProps) {
  const [open, setOpen] = useState(false);
  const focusTarget = useRef<FocusTarget>("first");
  const triggerRef = useRef<HTMLButtonElement>(null);
  // 閉じたときにフォーカスを戻す所。開くボタンから開いたときは null で、開くボタンへ戻す
  const returnTo = useRef<HTMLElement | null>(null);
  const menuRef = useRef<HTMLDivElement | null>(null);
  const menuId = useId();

  // 一覧は開いたときだけ描くので、一覧が付いたときに項目へフォーカスを移す。同じ関数のままにして、開いている間に
  // 描き直してもフォーカスを奪わない
  const attachMenu = useCallback((menu: HTMLDivElement | null) => {
    menuRef.current = menu;
    const items = menuItems(menu);
    (focusTarget.current === "first" ? items.at(0) : items.at(-1))?.focus();
  }, []);

  const openWith = (target: FocusTarget, from: HTMLElement | null = null) => {
    focusTarget.current = target;
    returnTo.current = from;
    setOpen(true);
  };

  // 外から開いたときは、最初の項目へ移し、閉じたら開いた所へ戻す
  useImperativeHandle(use(MenuHandleContext), () => ({
    open: (from) => {
      openWith("first", from);
    },
  }));

  // 閉じて、開いた所（開くボタンか、外から開いた所）へフォーカスを戻す
  const closeToTrigger = () => {
    (returnTo.current ?? triggerRef.current)?.focus();
    returnTo.current = null;
    setOpen(false);
  };

  const moveFocus = (key: string) => {
    const items = menuItems(menuRef.current);
    const index = items.findIndex((item) => item === document.activeElement);
    const last = items.length - 1;
    const next: Record<string, number> = {
      ArrowDown: index >= last ? 0 : index + 1,
      ArrowUp: index <= 0 ? last : index - 1,
      Home: 0,
      End: last,
    };
    items.at(next[key] ?? index)?.focus();
  };

  return (
    <div
      data-slot="menu"
      className={cn("relative", className)}
      onBlur={(event) => {
        // フォーカスが外へ出たら閉じる（ほかの場所を押したとき）
        if (open && !event.currentTarget.contains(event.relatedTarget)) {
          setOpen(false);
        }
      }}
    >
      <button
        ref={triggerRef}
        type="button"
        aria-label={label}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        // 開いている間は、押してもフォーカスを動かさない。WebKit（Safari・macOS の WKWebView）は押した button に
        // フォーカスを移さず、項目のフォーカスを外すだけなので、外へ出たとみなして閉じた後に click で開き直してしまうため
        onMouseDown={(event) => {
          if (open) {
            event.preventDefault();
          }
        }}
        onClick={() => {
          if (open) {
            closeToTrigger();
          } else {
            openWith("first");
          }
        }}
        onKeyDown={(event) => {
          if (event.key === "ArrowDown" || event.key === "ArrowUp") {
            event.preventDefault();
            openWith(event.key === "ArrowDown" ? "first" : "last");
          }
        }}
        // フォーカスの輪は晴天の focus-ring（2px 離す）。離した隙間は、置く面（カード）の色にする
        className={cn(
          "flex size-11 items-center justify-center rounded-sm text-foreground outline-none transition-colors duration-120 ease-standard hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-card [&_svg]:size-5",
          open && "bg-accent",
        )}
      >
        {icon}
      </button>
      {open ? (
        <div
          ref={attachMenu}
          id={menuId}
          role="menu"
          aria-label={label}
          tabIndex={-1}
          onKeyDown={(event) => {
            if (event.key === "Escape") {
              event.preventDefault();
              closeToTrigger();
            } else if (event.key === "Tab") {
              // Tab・Shift+Tab でも閉じる（Shift+Tab で開くボタンへ戻ると、フォーカスが Menu の中に残り onBlur では閉じない）。
              // React は既定の移動より先に閉じるのを描き、今の項目が外れるので、先に開くボタンへフォーカスを置く。
              // Shift+Tab は開くボタンで止め、Tab は既定どおり開くボタンの次へ移す
              if (event.shiftKey) {
                event.preventDefault();
              }
              closeToTrigger();
            } else if (["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) {
              event.preventDefault();
              moveFocus(event.key);
            }
          }}
          // 項目を選んだら、項目の操作より先に開くボタンへフォーカスを戻し、項目の操作が済んでから閉じる。
          // 先に閉じると、フォーカスの移りで React が閉じるのを描き終え、項目が外れて項目の操作が呼ばれないため
          onClickCapture={(event) => {
            if (isItem(event.target)) {
              triggerRef.current?.focus();
            }
          }}
          // 外から開いたときは、項目の操作が済んでから開いた所へ戻す（項目が開いた Dialog は、閉じるとそこへ戻る）
          onClick={(event) => {
            if (isItem(event.target)) {
              closeToTrigger();
            }
          }}
          className={cn(listClass, align === "start" ? "left-0" : "right-0")}
        >
          {children}
        </div>
      ) : null}
    </div>
  );
}

type MenuItemProps = Omit<React.ComponentProps<"button">, "type" | "role"> & {
  icon: React.ReactNode;
  // 削除などの危ない操作。最後に置き、MenuSeparator で分ける
  destructive?: boolean;
};

// Menu の1項目で、その場の操作をする
export function MenuItem({ icon, destructive = false, className, children, ...props }: MenuItemProps) {
  return (
    <button
      type="button"
      role="menuitem"
      tabIndex={-1}
      className={cn(itemClass, destructive && "font-bold text-destructive", className)}
      {...props}
    >
      {icon}
      {children}
    </button>
  );
}

type MenuLinkProps = Omit<React.ComponentProps<"a">, "role"> & {
  icon: React.ReactNode;
};

// Menu の1項目で、ほかの画面へ移る。画面の住所の道具を知らないように <a> の props をそのまま受ける。
// pc は TanStack Router の createLink で包む
export function MenuLink({ icon, className, children, ...props }: MenuLinkProps) {
  return (
    <a role="menuitem" tabIndex={-1} className={cn(itemClass, className)} {...props}>
      {icon}
      {children}
    </a>
  );
}

// Menu の項目の区切り。危ない操作の前に置く
export function MenuSeparator() {
  return <hr className="my-1 border-border" />;
}
