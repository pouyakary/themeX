{
  lib,
  buildGoModule,
  version ? "unstable",
}:

buildGoModule {
  pname = "themex";
  inherit version;

  src = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.unions [
      ./go.mod
      ./src
    ];
  };

  # themeX only uses the standard library.
  vendorHash = null;

  subPackages = [ "src" ];
  env.CGO_ENABLED = 0;
  ldflags = [
    "-s"
    "-w"
    "-X main.version=${version}"
  ];

  # Go names the binary after its directory.
  postInstall = "mv $out/bin/src $out/bin/themex";

  meta = {
    description = "Universal definition for editor and desktop color themes";
    homepage = "https://github.com/pouyakary/themeX";
    license = lib.licenses.asl20;
    mainProgram = "themex";
  };
}
