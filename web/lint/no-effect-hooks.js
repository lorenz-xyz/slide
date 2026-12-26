const effectHooks = new Set(['useEffect', 'useLayoutEffect', 'useInsertionEffect'])

export default {
  meta: { name: 'slide' },
  rules: {
    'no-effect-hooks': {
      create(context) {
        const reported = new Set()
        const report = (node, name) => {
          if (reported.has(node.start)) return
          reported.add(node.start)
          context.report({
            node,
            message: `${name} is banned. Derive values during render, handle actions in event handlers, and subscribe to external systems with useSyncExternalStore or a ref callback.`,
          })
        }
        return {
          Identifier(node) {
            if (effectHooks.has(node.name)) report(node, node.name)
          },
          MemberExpression(node) {
            if (node.computed && node.property.type === 'Literal' && effectHooks.has(node.property.value)) report(node.property, node.property.value)
          },
        }
      },
    },
  },
}
