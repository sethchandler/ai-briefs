{ pkgs ? import <nixpkgs> {} }:

pkgs.mkShell {
  buildInputs = with pkgs; [
    go
    gopls
  ];

  shellHook = ''
    echo "Welcome to the Go AI Briefs Shell!"
  '';
}
