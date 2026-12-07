/** Image slideshow helpers for the file preview. */

/** Seconds each image stays on screen. */
export const SLIDE_SECONDS = 4;

interface SlideItem {
  name: string;
  type: string;
  url: string;
}

/** Images in a folder listing, in listing order. */
export function slideshowImages<T extends SlideItem>(items: T[] | null): T[] {
  return (items ?? []).filter((item) => item.type === "image");
}

/**
 * URL of the image after `currentName`, wrapping to the first one.
 * Null when there is nothing else to show.
 */
export function nextSlide(
  items: SlideItem[] | null,
  currentName: string
): string | null {
  const images = slideshowImages(items);
  if (images.length < 2) return null;
  const index = images.findIndex((item) => item.name === currentName);
  return images[(index + 1) % images.length].url;
}
