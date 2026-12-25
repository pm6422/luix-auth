import { useState } from "react";
import { ActionIconButton, cn } from "@luixtech/ui";
import { CheckCircleBoldDuotone, CopyLinear } from "solar-icon-set";
import { toast } from "sonner";

interface CopyButtonProps {
  value: string;
  label?: string;
  successMessage?: string;
  className?: string;
}

/**
 * Borderless icon copy button with instant copied feedback.
 */
export function CopyButton({
  value,
  label = "复制",
  successMessage = "已复制到剪贴板",
  className,
}: CopyButtonProps) {
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
      toast.success(successMessage);
      window.setTimeout(() => setCopied(false), 1500);
    } catch {
      toast.error("复制失败，请手动复制");
    }
  };

  return (
    <ActionIconButton
      label={label}
      onClick={() => void handleCopy()}
      className={cn("size-7", className)}
    >
      {copied ? (
        <CheckCircleBoldDuotone size={14} className="text-emerald-500" />
      ) : (
        <CopyLinear size={14} />
      )}
    </ActionIconButton>
  );
}
