"use client";

import { Button } from "@/components/ui/button";
import type { ComponentProps } from "react";

interface SubmitButtonProps extends Omit<ComponentProps<typeof Button>, "type"> {
  isLoading?: boolean;
  loadingText?: string;
}

export function SubmitButton({
  isLoading = false,
  loadingText = "Memproses...",
  children,
  disabled,
  ...props
}: SubmitButtonProps) {
  return (
    <Button type="submit" disabled={disabled || isLoading} {...props}>
      {isLoading ? loadingText : children}
    </Button>
  );
}
