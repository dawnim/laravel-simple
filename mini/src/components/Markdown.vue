<script setup lang="ts">
  import { computed } from 'vue'
  import { Marked } from 'marked'
  import { resource } from '../forum'
  const props = defineProps<{ content: string; base: string }>()
  const html = computed(() => {
    const md = new Marked({
      breaks: true,
      renderer: {
        html: ({ text }) => text.replace(/</g, '&lt;').replace(/>/g, '&gt;'),
        image: ({ href }) => {
          const id = /^attachment:(\d+)$/.exec(href)?.[1]
          return id
            ? '<img style="display:block;max-width:100%;height:auto;border-radius:10px" src="' +
                resource(props.base + '/attachments/' + id) +
                '"/>'
            : ''
        },
        link({ href, tokens }) {
          const text = this.parser.parseInline(tokens)
          return /^https?:/.test(href) && text !== href
            ? text + ' (' + href.replace(/</g, '&lt;').replace(/>/g, '&gt;') + ')'
            : text
        },
        paragraph({ tokens }) {
          return '<p style="margin:0 0 10px">' + this.parser.parseInline(tokens) + '</p>'
        }
      }
    })
    return md.parse(props.content, { async: false })
  })
</script>
<template>
  <rich-text :nodes="html" :user-select="true" class="markdown" />
</template>
<style>
  .markdown {
    display: block;
    word-break: break-word;
    line-height: 1.8;
    overflow-x: auto;
  }
</style>
