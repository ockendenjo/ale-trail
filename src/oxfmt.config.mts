import {defineConfig} from "oxfmt";

export default defineConfig({
    printWidth: 120,
    tabWidth: 4,
    bracketSpacing: false,
    singleQuote: false,
    htmlWhitespaceSensitivity: "css",
    sortPackageJson: false,
    associations: [
        {
            files: ["*.html"],
            language: "angular-html",
        },
    ],
    ignorePatterns: ["package-lock.json"],
});
