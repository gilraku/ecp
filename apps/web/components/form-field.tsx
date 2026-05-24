"use client";

import { type FieldPath, type FieldValues, type Control } from "react-hook-form";
import {
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";

interface FormFieldWrapperProps<TFieldValues extends FieldValues> {
  control: Control<TFieldValues>;
  name: FieldPath<TFieldValues>;
  label: string;
  children: (
    field: React.InputHTMLAttributes<HTMLInputElement> & {
      name: string;
      onBlur: () => void;
      onChange: (event: React.ChangeEvent<HTMLInputElement>) => void;
      value: unknown;
      disabled?: boolean;
      ref?: React.Ref<HTMLInputElement>;
    }
  ) => React.ReactNode;
}

export function FormFieldWrapper<TFieldValues extends FieldValues>({
  control,
  name,
  label,
  children,
}: FormFieldWrapperProps<TFieldValues>) {
  return (
    <FormField
      control={control}
      name={name}
      render={({ field }) => (
        <FormItem>
          <FormLabel>{label}</FormLabel>
          <FormControl>{children(field as never)}</FormControl>
          <FormMessage />
        </FormItem>
      )}
    />
  );
}
