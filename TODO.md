# TODO

## Scope

- Project initializator
- Set up git init
- Set up package manager (go, bun, npm)
- set up formatters ()

The all will be a CLI

```sh
init my-project
init my-project -y

# output
- Initialize git? [y/N]
- Initialize mise w/ env var management [y/N]
- Initialize editorconfig [y/N]
- Initialize package manager? [y/N]
- Initialize formatters & linters? [y/N]
- Initialize test framework? [y/N]
- Initialize AI Skills? [y/N]
- Select a stack to initialize [astro, cobra, none] [y/N]
```

Once the use select the Package Manager, we know the language and can filter out the linting, formating and testing framework

## Tasks

- [x] set up cobra project with cobra cli
- [x] set up git
- [ ] set up mise
- [ ] set up other tools
- [ ] set up execution pipelines

## Architecture

### Entities

- Questions{ git, mise, linters, formatters }
- Initializers{ git, mise, linters, formatters }
- Project{ packageManager, language, linters, formatters }

### Services

- git
