# Notes and Tips for Pandoc

## LaTeX as intermediate format

> **Not used for this paper (2026-12-06).** The LaTeX round trip turned every table with
> wrapped columns into raw `&` text, because pandoc's LaTeX reader cannot read back its own
> `p{}` column specs, and it dropped the filters' Word page breaks. The build scripts now
> convert markdown to docx directly. Kept for reference.

For complex structrue, use `LaTeX` as intermediate format.
<https://stackoverflow.com/questions/14249811/markdown-to-docx-including-complex-template>

```bash
pandoc -f markdown -t latex -o mydoc.tex mydoc.md && \
pandoc -f latex -t docx --data-dir=docs/rendering/ -o mydoc.docx mydoc.tex
```

```bash
# Single command with pipe
pandoc -t latex mydoc.md | pandoc -f latex --data-dir=docs/rendering/ -o mydoc.docx
```



## References

- [Stckoverflow - Markdown to docx, including complex template](https://stackoverflow.com/questions/14249811/markdown-to-docx-including-complex-template)
