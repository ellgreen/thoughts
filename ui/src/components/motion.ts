import type { Transition } from "motion/react";

export const quick: Transition = { duration: 0.12, ease: "easeOut" };
export const enter: Transition = { duration: 0.18, ease: "easeOut" };
export const move: Transition = { type: "spring", stiffness: 340, damping: 35, mass: 0.9 };
export const thud: Transition = { type: "spring", stiffness: 520, damping: 26 };
export const pass = 0.7;

export const printIn = { scale: 0.94 };
export const printed = { scale: 1 };
