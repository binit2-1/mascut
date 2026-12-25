// Motion FAQs Accordion from Unlumen UI (https://ui.unlumen.com), MIT.
// Changed for Mascut: dark colours, smaller type, the question is a heading,
// closed answers are out of the tab order, and motion follows the system setting.

import { MotionConfig, motion } from "motion/react";
import * as React from "react";

export interface MotionAccordionItem {
  question: React.ReactNode;
  answer: React.ReactNode;
}

export interface MotionAccordionProps {
  items: MotionAccordionItem[];
  /** @default 10 */
  gap?: number;
  className?: string;
}

function AccordionItem({
  item,
  isOpen,
  onToggle,
  itemId,
  panelId,
}: {
  item: MotionAccordionItem;
  isOpen: boolean;
  onToggle: () => void;
  itemId: string;
  panelId: string;
}) {
  const contentRef = React.useRef<HTMLDivElement>(null);
  const [contentH, setContentH] = React.useState(0);

  React.useEffect(() => {
    const el = contentRef.current;
    if (!el) return;
    const ro = new ResizeObserver(() => setContentH(el.scrollHeight));
    ro.observe(el);
    setContentH(el.scrollHeight);
    return () => ro.disconnect();
  }, []);

  return (
    <motion.div
      layout
      className="overflow-hidden rounded-[22px] bg-card text-ink"
      transition={{ type: "spring", stiffness: 280, damping: 28, mass: 0.9 }}
      animate={{ scale: isOpen ? 1 : 0.985 }}
      initial={false}
      style={{ originX: 0.5, originY: 0 }}
    >
      <h3>
        <button
          id={itemId}
          type="button"
          aria-controls={panelId}
          aria-expanded={isOpen}
          onClick={onToggle}
          className="flex w-full cursor-pointer select-none items-center justify-between gap-4 rounded-[22px] py-4 pr-3 pl-6 text-left focus-visible:-outline-offset-2"
        >
          <span className="text-[17px] font-medium leading-snug">{item.question}</span>

          <motion.span
            aria-hidden="true"
            initial={false}
            animate={{
              rotate: isOpen ? 180 : 0,
              scale: isOpen ? 1.05 : 1,
            }}
            transition={{ type: "spring", stiffness: 480, damping: 28 }}
            className="inline-flex size-10 shrink-0 items-center justify-center text-soft"
          >
            {isOpen ? (
              <svg width="14" height="14" viewBox="0 0 14 2" fill="none" aria-hidden>
                <path d="M1 1h12" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" />
              </svg>
            ) : (
              <svg width="14" height="14" viewBox="0 0 14 14" fill="none" aria-hidden>
                <path d="M7 1v12M1 7h12" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" />
              </svg>
            )}
          </motion.span>
        </button>
      </h3>

      <motion.div
        id={panelId}
        role="region"
        aria-labelledby={itemId}
        data-answer
        inert={!isOpen}
        animate={{
          height: isOpen ? contentH : 0,
          opacity: isOpen ? 1 : 0,
        }}
        initial={false}
        transition={{
          height: { type: "spring", stiffness: 340, damping: 34, mass: 0.9 },
          opacity: { duration: 0.2, ease: "easeOut" },
        }}
        style={{ overflow: "hidden" }}
      >
        <motion.div
          ref={contentRef}
          animate={{ y: isOpen ? 0 : -8 }}
          transition={{
            type: "spring",
            stiffness: 360,
            damping: 30,
            mass: 0.8,
          }}
          className="px-6 pb-6"
        >
          <p className="max-w-[62ch] text-base leading-7 text-soft">{item.answer}</p>
        </motion.div>
      </motion.div>
    </motion.div>
  );
}

export function MotionAccordion({ items, gap = 10, className }: MotionAccordionProps) {
  const rawId = React.useId();
  const baseId = `accordion-${rawId.replace(/:/g, "")}`;

  const [openIndex, setOpenIndex] = React.useState<number | null>(null);

  const toggle = (i: number) => setOpenIndex((prev) => (prev === i ? null : i));

  return (
    <MotionConfig reducedMotion="user">
      <div className={className}>
        <div className="flex flex-col" style={{ gap }}>
          {items.map((item, i) => (
            <AccordionItem
              key={String(item.question)}
              item={item}
              isOpen={openIndex === i}
              onToggle={() => toggle(i)}
              itemId={`${baseId}-trigger-${i}`}
              panelId={`${baseId}-panel-${i}`}
            />
          ))}
        </div>
      </div>
    </MotionConfig>
  );
}
