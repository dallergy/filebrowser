import { describe, it, expect } from "vitest";
import { nextSlide, slideshowImages } from "@/utils/slideshow";

const item = (name: string, type: string) => ({
  name,
  type,
  url: `/files/album/${name}`,
});

const listing = [
  item("notes.txt", "text"),
  item("a.jpg", "image"),
  item("clip.mp4", "video"),
  item("b.png", "image"),
  item("c.webp", "image"),
];

describe("slideshow", () => {
  it("only includes images", () => {
    expect(slideshowImages(listing).map((i) => i.name)).toEqual([
      "a.jpg",
      "b.png",
      "c.webp",
    ]);
    expect(slideshowImages(null)).toEqual([]);
  });

  it("advances through images and skips other files", () => {
    expect(nextSlide(listing, "a.jpg")).toBe("/files/album/b.png");
    expect(nextSlide(listing, "b.png")).toBe("/files/album/c.webp");
  });

  it("wraps around to the first image", () => {
    expect(nextSlide(listing, "c.webp")).toBe("/files/album/a.jpg");
  });

  it("starts from the first image when the current file is not an image", () => {
    expect(nextSlide(listing, "clip.mp4")).toBe("/files/album/a.jpg");
  });

  it("has nothing to show with fewer than two images", () => {
    expect(nextSlide([item("only.jpg", "image")], "only.jpg")).toBeNull();
    expect(nextSlide([], "x")).toBeNull();
    expect(nextSlide(null, "x")).toBeNull();
  });
});
