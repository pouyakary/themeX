{
  lib,
  buildGoModule,
  fetchurl,
  version ? "unstable",
  # A VS Code release to check color keys against, instead of the checked-in list.
  vscodeVersion ? null,
  vscodeColorsHash ? lib.fakeHash,
}:

let
  vscodeColors = fetchurl {
    # With the version in the name, a stale hash fails instead of reusing the old file.
    name = "vscode-${vscodeVersion}-known-variables.json";
    url = "https://raw.githubusercontent.com/microsoft/vscode/${vscodeVersion}/build/lib/stylelint/vscode-known-variables.json";
    hash = vscodeColorsHash;
  };
in
buildGoModule {
  pname = "themex";
  inherit version;

  src = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.unions [
      ./go.mod
      ./cmd
      ./internal
      ./schemas # for the tests
    ];
  };

  # themeX only uses the standard library.
  vendorHash = null;

  preBuild = lib.optionalString (vscodeVersion != null) ''
    rm internal/adapter/vscode/known_colors/*.json
    cp ${vscodeColors} internal/adapter/vscode/known_colors/${vscodeVersion}.json
  '';

  env.CGO_ENABLED = 0;
  ldflags = [
    "-s"
    "-w"
    "-X main.version=${version}"
  ];

  meta = {
    description = "Universal definition for editor and desktop color themes";
    homepage = "https://github.com/pouyakary/themeX";
    license = lib.licenses.asl20;
    mainProgram = "themex";
  };
}
