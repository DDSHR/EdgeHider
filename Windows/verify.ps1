param([Parameter(Mandatory)][string]$Path)
$ErrorActionPreference = 'Stop'
$file = Get-Item -LiteralPath $Path
$sig = Get-AuthenticodeSignature -LiteralPath $file.FullName
if ($sig.Status -ne 'Valid' -or $sig.SignatureType -ne 'Authenticode' -or
    !$sig.TimeStamperCertificate -or
    $sig.SignerCertificate.GetNameInfo('SimpleName', $false) -ne 'SignPath Foundation') {
    throw "Missing or untrusted EdgeHider signature, publisher or timestamp ($($sig.Status))"
}
if ($file.VersionInfo.ProductName -cne 'EdgeHider' -or $file.VersionInfo.ProductVersion -ne '1.2.1.0') {
    throw 'Signed product or version mismatch'
}
