import plugin from "tailwindcss/plugin";

export default plugin(({ matchUtilities, theme }) => {
  matchUtilities(
    {
      slots(value) {
        const match = /^(\d+)(?:-([\w-]+))?$/.exec(value);
        if (!match) return {};
        const [, count, name] = match;
        const color = name ? theme(`colors.${name}`) : "rgb(255 255 255 / 25%)";
        if (typeof color !== "string") return {};
        return {
          "@apply slot-layout": {},
          "--slot-count": count,
          "--slot-color": color,
        };
      },
    },
    // Pass the full suffix through so slots-25-gray-300 can have two arguments.
    { values: { __BARE_VALUE__: ({ value }) => value } },
  );
});
