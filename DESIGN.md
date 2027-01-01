---
name: Sprout
description: A quiet, neutral study surface for reviewing English vocabulary.
colors:
  background: "oklch(1 0 0)"
  foreground: "oklch(0.145 0 0)"
  card: "oklch(1 0 0)"
  primary: "oklch(0.205 0 0)"
  primary-foreground: "oklch(0.985 0 0)"
  muted: "oklch(0.97 0 0)"
  muted-foreground: "oklch(0.556 0 0)"
  border: "oklch(0.922 0 0)"
  ring: "oklch(0.708 0 0)"
  destructive: "oklch(0.577 0.245 27.325)"
typography:
  body:
    fontFamily: "Be Vietnam Pro, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.5
    letterSpacing: "0em"
  label:
    fontFamily: "Be Vietnam Pro, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 600
    lineHeight: 1.25
    letterSpacing: "0em"
  title:
    fontFamily: "Be Vietnam Pro, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 600
    lineHeight: 1.33
    letterSpacing: "0em"
  display:
    fontFamily: "Be Vietnam Pro, sans-serif"
    fontSize: "2.25rem"
    fontWeight: 600
    lineHeight: 1.11
    letterSpacing: "0em"
rounded:
  md: "0.5rem"
  lg: "0.625rem"
  xl: "0.875rem"
spacing:
  page-gutter: "1rem"
  card-padding: "1.5rem"
  control-height: "2.5rem"
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-foreground}"
    typography: "{typography.label}"
    rounded: "{rounded.lg}"
    height: "2.5rem"
    padding: "0 0.625rem"
  button-primary-hover:
    backgroundColor: "oklch(0.205 0 0 / 80%)"
  button-destructive:
    backgroundColor: "oklch(0.577 0.245 27.325 / 10%)"
    textColor: "{colors.destructive}"
    typography: "{typography.label}"
    rounded: "{rounded.lg}"
    height: "2.5rem"
  button-ghost:
    backgroundColor: "transparent"
    textColor: "{colors.foreground}"
    typography: "{typography.label}"
    rounded: "{rounded.lg}"
    height: "2.5rem"
  input:
    backgroundColor: "transparent"
    textColor: "{colors.foreground}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    height: "2.5rem"
    padding: "0 0.625rem"
  card:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.xl}"
    padding: "1.5rem"
---

# Design System: Sprout

## Overview

**Creative North Star: "The Quiet Flashcard"**

Sprout is a desk with one card on it. Nothing decorates the page, because the only thing the learner should notice is the English word and the decision they make about it. The interface stays monochrome and near-flat, so the four rating buttons are the only colour in view when a card is answered.

The system comes from the shadcn/ui neutral theme. Surfaces are separated by a 1px hairline, not by shadow. Type carries the hierarchy, and the word under review is the largest thing on the page.

**Key Characteristics:**
- Neutral only: near-black ink on white, or near-white on near-black in dark mode.
- Flat: no shadows; borders and tonal fills define every surface.
- One narrow column (36rem), built for a phone first.
- Be Vietnam Pro throughout, with Vietnamese diacritics rendered cleanly.

## Colors

A strictly achromatic palette in OKLCH (chroma 0), with one chromatic exception: the four review ratings.

### Primary / Neutral
- **Ink** (`primary`, oklch(0.205 0 0)): The solid button fill and the strongest action colour. In dark mode it inverts to near-white (oklch(0.922 0 0)).
- **Paper** (`background`, oklch(1 0 0)): Page background. Dark mode: oklch(0.145 0 0).
- **Foreground** (`foreground`, oklch(0.145 0 0)): Body text and the word under review. Dark mode: oklch(0.985 0 0).
- **Muted Grey** (`muted-foreground`, oklch(0.556 0 0)): Counters, secondary labels, the state tag in the word list, and input placeholders.
- **Hairline** (`border`, oklch(0.922 0 0)): Card outlines, the nav rule, input outlines, list dividers.
- **Focus Grey** (`ring`, oklch(0.708 0 0)): Focus ring at 50% opacity.

### Destructive
- **Alarm Red** (`destructive`, oklch(0.577 0.245 27.325)): Error text and the delete action (on a 10% tint fill).

### Rating (hard-coded, not tokens)
- **Again** `bg-red-700`, **Hard** `bg-amber-800`, **Good** `bg-green-800`, **Easy** `bg-blue-700`. Each has white text and a hover at 85% opacity.

### Named Rules
**The Neutral Ink Rule.** UI chrome is achromatic. Colour is reserved for the four rating buttons, which encode meaning.

**The One Red Rule.** Red means error or deletion only. It never decorates.

## Typography

**Body / Label / Title / Display Font:** Be Vietnam Pro, with `sans-serif` fallback. Loaded through `next/font/google` with the `vietnamese` and `latin` subsets, weights 400 and 600.

### Hierarchy
- **Display** (600, 2.25rem / 36px, line-height 1.11): The English word under review (`text-4xl`).
- **Title** (600, 1.5rem / 24px, line-height 1.33): Page headings such as "Đăng nhập" and "Thêm từ" (`text-2xl`).
- **Body** (400, 1rem / 16px, line-height 1.5): Inputs (`text-base`). The meaning line under the word is always 1.25rem (`text-xl`).
- **Label** (600, 0.875rem / 14px): Buttons, field labels, navigation (`text-sm`).
- **Caption** (400, 0.75rem / 12px): Rating intervals, state tags, and the word-list state (`text-xs`).

Words are set in `lang="en"`, so the font's Latin shapes and hyphenation follow English rules.

## Layout

- Single column, `max-width: 36rem` (`max-w-xl`), centred, with a 1rem gutter on each side and 2.5rem bottom padding.
- Top navigation: two links on the left, sign-out right-aligned, 1rem gap, 0.75rem padding top and bottom, hairline below.
- Review screen: a counters line, then the card, then a full-width reveal button or a 4-column rating grid. Spacing between blocks is 1.5rem.
- Forms stack fields with 1rem gaps. A label sits 0.5rem above its input.
- Touch targets: controls are 2.5rem tall (`h-10`). The reveal button is 3rem (`h-12`). Rating buttons size to their content, with a two-line label.
- The app defines no breakpoints of its own. The only responsive rule is Tailwind's `md:` (48rem), which sets inputs to 0.875rem.

## Elevation & Depth

Flat. No shadows are used anywhere. Depth comes from the hairline border (`border`) and from tonal fills (muted background for hover and ghost states).

**Shadow Vocabulary:** none.

**The Hairline Rule.** A surface is separated by a 1px border in `border`, never by a shadow.

## Shapes

- Controls (buttons and inputs): radius 0.625rem (`rounded-lg`).
- Cards: radius 0.875rem (`rounded-xl`).
- Borders: 1px solid, `border` token. Inputs use the same colour.
- Focus: 3px ring at 50% of `ring`, plus a border change to `ring`.
- Invalid fields: border and ring switch to `destructive`.

## Components

**Primary button.** Solid ink fill, near-white label, 2.5rem tall, 0.625rem radius, label style. Used for the main action of every form and for "Hiện đáp án". Hover drops to 80% opacity. Disabled: 50% opacity with pointer events off. Focus: 3px ring at 50%.

**Ghost button.** No fill, foreground label. Used for sign-out. Hover shows a muted background.

**Destructive button.** 10% red tint with red label. Used for delete in the word list. Hover raises the tint to 20%.

**Link button.** Underlined text link. Used to switch between sign-in and registration.

**Rating buttons.** Four equal columns, coloured per rating (see Colors), white text. Each shows its name in bold, with the next interval beneath in caption size. Enabled with keys 1–4 and disabled while a request is in flight (50% opacity).

**Input.** Transparent fill, 1px `border` outline, 2.5rem tall, body text. Placeholder in Muted Grey. Focus ring as above. Invalid: red border and ring. Label above, error text below in red at label size.

**Card (review).** Bordered surface (`border`), 0.875rem radius, 1.5rem padding, minimum height 13rem, centred content. Holds the word and, after reveal, its meaning and example.

**Navigation.** Text links. The current page is bold, underlined, and in full foreground; others are muted. Hidden on the login screen.

**Word row.** Bold English term, muted state tag, meaning below, with a destructive text button aligned right. Rows are separated by hairlines.

## Do's and Don'ts

### Do:
- **Do** keep the word under review as the largest element on the screen (36px, weight 600).
- **Do** keep every interactive control at least 2.5rem tall.
- **Do** use the `primary` ink fill for exactly one main action per screen.
- **Do** separate surfaces with a 1px `border` line, not a shadow.
- **Do** mark English text with `lang="en"`.
- **Do** keep the four rating colours as the only chromatic elements on the review screen.

### Don't:
- **Don't** add shadows or gradients to cards, buttons or inputs.
- **Don't** introduce a new accent colour. The neutral palette plus the four ratings is the whole palette.
- **Don't** use red for anything other than errors and deletion.
- **Don't** set text smaller than 12px.
- **Don't** replace Be Vietnam Pro with a system face.
- **Don't** make the review card wider than the 36rem column.
