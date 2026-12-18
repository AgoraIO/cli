class AgoraCli < Formula
  desc "Command-line tool for Agora developer onboarding"
  homepage "https://github.com/AgoraIO/cli"
  version "0.2.13"
  license "MIT"

  digests = {
    "darwin_amd64" => "9c333c9cb9a7aad5df0486b2727dffe92a3af058e9246b713cabd5d4ad23b3ab",
    "darwin_arm64" => "fe3b47aa9cdbc6b91e3658268d20cb2ffc8401011e14b7705e16b6dafed2783d",
    "linux_amd64" => "70c7d56f4edff77b0f920f66e330144bb5768199e50e164e233a9542b5900329",
    "linux_arm64" => "50133248dba35f8f8e609bd6ed050e858025c1e2b92bfe61391535e44cb76038",
  }
  platform = nil
  on_macos do
    on_arm   { platform = "darwin_arm64" }
    on_intel { platform = "darwin_amd64" }
  end
  on_linux do
    on_arm   { platform = "linux_arm64" }
    on_intel { platform = "linux_amd64" }
  end
  archive = "v#{version}/agora-cli_v#{version}_#{platform}.tar.gz"
  url "https://dl.agora.io/cli/releases/#{archive}"
  mirror "https://github.com/AgoraIO/cli/releases/download/#{archive}"
  sha256 digests.fetch(platform)

  def install
    bin.install "agora"
  end

  test do
    assert_equal version.to_s, JSON.parse(shell_output("#{bin}/agora version --json")).fetch("data").fetch("version")
  end
end
