{
  lib,
  buildGoModule,
  templ,
  go_1_27,
}:

let
  pname = "mdnote";
  version = "0.0.0";
in
(buildGoModule.override { go = go_1_27; }) {
  inherit pname version;

  vendorHash = import ./vendorHash.nix;

  src = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.unions [
      ./cmd
      ./internal
      ./go.mod
      ./go.sum
      ./templates
    ];
  };

  nativeBuildInputs = [ templ ];

  preBuild = ''
    templ generate
  '';

  env = {
    CGO_ENABLED = 0;
    GOEXPERIMENT = "jsonv2";
  };
  doCheck = false;
  tags = [
    "netgo"
    "osusergo"
  ];

  ldflags = [
    "-s"
    "-w"
    "-X github.com/x2v0/mdnote/internal/version.Version=${version}"
    "-X github.com/x2v0/mdnote/internal/version.Commit=unknown"
    "-X github.com/x2v0/mdnote/internal/version.BuildDate=unknown"
  ];

  meta = with lib; {
    description = "Blazing-fast markdown site generator with live reload";
    homepage = "https://github.com/LarsArtmann/mdnote";
    license = licenses.unfree;
    mainProgram = pname;
  };
}
